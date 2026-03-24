package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	genaiopenai "github.com/achetronic/adk-utils-go/genai/openai"
	"github.com/joho/godotenv"
	mcp "github.com/modelcontextprotocol/go-sdk/mcp"
	adkagent "google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/runner"
	"google.golang.org/adk/session"
	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/mcptoolset"
	"google.golang.org/genai"
)

func main() {
	_ = godotenv.Load()

	civicURL := requireEnv("CIVIC_URL")
	civicToken := requireEnv("CIVIC_TOKEN")
	openRouterKey := requireEnv("OPENROUTER_API_KEY")
	model := os.Getenv("OPENROUTER_MODEL")
	if model == "" {
		model = "anthropic/claude-sonnet-4"
	}

	ctx := context.Background()

	// --- LLM (OpenRouter) ---
	llm := genaiopenai.New(genaiopenai.Config{
		APIKey:    openRouterKey,
		BaseURL:   "https://openrouter.ai/api/v1",
		ModelName: model,
	})

	// HTTP client with bearer auth for Civic.
	httpClient := &http.Client{
		Transport: &bearerTransport{
			token: civicToken,
			base:  http.DefaultTransport,
		},
	}

	// --- Eager tool discovery via raw MCP client ---
	probeTransport := &mcp.StreamableClientTransport{
		Endpoint:             civicURL,
		HTTPClient:           httpClient,
		DisableStandaloneSSE: true,
	}
	probeClient := mcp.NewClient(&mcp.Implementation{
		Name:    "civic-adk-ref-probe",
		Version: "0.1.0",
	}, nil)
	probeSession, err := probeClient.Connect(ctx, probeTransport, nil)
	if err != nil {
		fatal("mcp probe connect: %v", err)
	}
	toolResult, err := probeSession.ListTools(ctx, nil)
	if err != nil {
		fatal("mcp list tools: %v", err)
	}
	var toolNames []string
	for _, t := range toolResult.Tools {
		toolNames = append(toolNames, t.Name)
	}
	fmt.Printf("Discovered %d tools: %s\n", len(toolNames), strings.Join(toolNames, ", "))
	probeSession.Close()

	// --- Civic MCP toolset (for the agent) ---
	agentTransport := &mcp.StreamableClientTransport{
		Endpoint:             civicURL,
		HTTPClient:           httpClient,
		DisableStandaloneSSE: true,
	}
	mcpTools, err := mcptoolset.New(mcptoolset.Config{
		Transport: agentTransport,
	})
	if err != nil {
		fatal("mcp toolset: %v", err)
	}

	// --- ADK Agent ---
	root, err := llmagent.New(llmagent.Config{
		Name:        "civic_assistant",
		Description: "Reference agent using Civic MCP tools via ADK Go.",
		Instruction: "You are a helpful assistant. Use the available tools when they can help answer the user's question.",
		Model:       llm,
		Toolsets:    []tool.Toolset{mcpTools},
	})
	if err != nil {
		fatal("llm agent: %v", err)
	}

	// --- Runner + Session ---
	sessionSvc := session.InMemoryService()
	r, err := runner.New(runner.Config{
		AppName:        "civic-adk-ref-go",
		Agent:          root,
		SessionService: sessionSvc,
	})
	if err != nil {
		fatal("runner: %v", err)
	}

	sess, err := sessionSvc.Create(ctx, &session.CreateRequest{
		AppName: "civic-adk-ref-go",
		UserID:  "user-1",
	})
	if err != nil {
		fatal("session create: %v", err)
	}

	// --- Send message and print response ---
	userContent := &genai.Content{
		Role: "user",
		Parts: []*genai.Part{
			{Text: "What tools do you have?"},
		},
	}

	fmt.Println("\nSending: \"What tools do you have?\"")
	fmt.Println("---")

	for event, err := range r.Run(ctx, "user-1", sess.Session.ID(), userContent, adkagent.RunConfig{}) {
		if err != nil {
			fatal("runner event: %v", err)
		}
		if event == nil || event.Content == nil {
			continue
		}
		for _, part := range event.Content.Parts {
			switch {
			case part.FunctionCall != nil:
				args := formatArgs(part.FunctionCall.Args)
				fmt.Printf("[tool call] %s(%s)\n", part.FunctionCall.Name, args)
			case part.FunctionResponse != nil:
				result := formatArgs(part.FunctionResponse.Response)
				fmt.Printf("[tool result] %s -> %s\n", part.FunctionResponse.Name, truncate(result, 200))
			case part.Text != "":
				fmt.Print(part.Text)
			}
		}
	}
	fmt.Println()
}

// bearerTransport injects the Authorization header into every outbound request.
type bearerTransport struct {
	token string
	base  http.RoundTripper
}

func (t *bearerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("Authorization", "Bearer "+t.token)
	return t.base.RoundTrip(req)
}

func requireEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		fmt.Fprintf(os.Stderr, "error: %s is required\n", key)
		os.Exit(1)
	}
	return v
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(1)
}

func formatArgs(m map[string]any) string {
	if len(m) == 0 {
		return ""
	}
	b, err := json.Marshal(m)
	if err != nil {
		return fmt.Sprintf("%v", m)
	}
	return string(b)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
