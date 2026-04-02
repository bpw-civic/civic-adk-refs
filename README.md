# Civic MCP Hub — ADK Reference Agents

Reference implementations showing how to build AI agents that connect to [Civic's MCP Hub](https://www.civic.com) using Google's [Agent Development Kit (ADK)](https://google.github.io/adk-docs/). Provided in both **TypeScript** and **Go**.

Each implementation creates an agent that connects to Civic's MCP Hub, discovers available tools, and demonstrates tool invocation through a simple test prompt.

## Architecture

Both implementations follow the same ADK pattern:

```
User Message
    |
    v
  Runner  -->  LlmAgent  -->  LLM (Gemini / Claude via OpenRouter)
    |              |
    |              v
    |         MCPToolset  --(HTTP/StreamableHTTP)-->  Civic MCP Hub
    |              |
    v              v
  Session     Tool Discovery + Invocation
```

**Core components:**

| Component | Purpose |
|-----------|---------|
| **LlmAgent** | Wraps an LLM with instructions and tools |
| **MCPToolset** | Connects to Civic's MCP Hub, discovers and invokes tools |
| **Runner** | Orchestrates agent execution and streams response events |
| **SessionService** | Manages conversation state (in-memory for these demos) |

## Quick Start

### Prerequisites

- A [Civic](https://www.civic.com) account with MCP Hub access
- A Civic bearer token (generate from the Civic dashboard — these are time-limited)
- **TypeScript:** Node.js (v18+)
- **Go:** Go 1.23+

### TypeScript

Uses **Google Gemini 2.5 Flash** as the LLM.

```bash
cd ts
npm install
cp .env.example .env
# Edit .env with your keys
npm start
```

**Environment variables:**

| Variable | Required | Description |
|----------|----------|-------------|
| `GOOGLE_GENAI_API_KEY` | Yes | Google Gemini API key |
| `CIVIC_URL` | Yes | Civic MCP Hub endpoint (includes `accountId` and `profile` query params) |
| `CIVIC_TOKEN` | Yes | Bearer token from Civic dashboard |

### Go

Uses **OpenRouter** as the LLM gateway (defaults to Claude Sonnet 4).

```bash
cd go
cp .env.example .env
# Edit .env with your keys
go run main.go
```

**Environment variables:**

| Variable | Required | Description |
|----------|----------|-------------|
| `CIVIC_URL` | Yes | Civic MCP Hub endpoint (includes `accountId` and `profile` query params) |
| `CIVIC_TOKEN` | Yes | Bearer token from Civic dashboard |
| `OPENROUTER_API_KEY` | Yes | [OpenRouter](https://openrouter.ai) API key |
| `OPENROUTER_MODEL` | No | Model to use (default: `anthropic/claude-sonnet-4`) |

## How It Works

### Civic MCP Hub Connection

Both implementations connect to Civic's MCP Hub over HTTP using the [Model Context Protocol](https://modelcontextprotocol.io/) (MCP). Authentication is via a Bearer token injected into request headers.

**TypeScript** handles this natively through `MCPToolset`'s `StreamableHTTPConnectionParams`:

```ts
const mcpToolset = new MCPToolset({
  type: 'StreamableHTTPConnectionParams',
  url: civicUrl,
  transportOptions: {
    requestInit: {
      headers: { Authorization: `Bearer ${civicToken}` },
    },
  },
});
```

**Go** uses a custom `http.RoundTripper` to inject the Bearer token into every outbound request:

```go
httpClient := &http.Client{
    Transport: &bearerTransport{
        token: civicToken,
        base:  http.DefaultTransport,
    },
}
```

### Tool Discovery

Once connected, MCP Hub exposes its available tools (integrations) to the agent. The agent's LLM can then decide which tools to call based on the user's message.

The **Go version** includes an explicit "probe" step that connects to the hub, lists all tools, and prints them before the agent runs — useful for debugging and transparency. The **TypeScript version** lets the MCPToolset handle discovery implicitly.

### Response Streaming

Both implementations stream responses from the runner:

- **TypeScript:** Uses `for await...of` with `runner.runAsync()`, filtering for final responses via `isFinalResponse()`
- **Go:** Uses Go's range-over-func with `runner.Run()`, processing each event's parts by type (`FunctionCall`, `FunctionResponse`, `Text`)

## Implementation Comparison

| | TypeScript | Go |
|---|---|---|
| **Lines of code** | ~84 | ~196 |
| **LLM** | Google Gemini 2.5 Flash | OpenRouter (configurable, default Claude Sonnet 4) |
| **ADK package** | `@google/adk` v0.5.0 | `google.golang.org/adk` v1.0.0 |
| **Auth approach** | Headers in transport options | Custom `http.RoundTripper` |
| **Tool discovery** | Implicit (via MCPToolset) | Explicit probe + logging |
| **Event handling** | Filter for final text | Per-part type switching (calls, results, text) |

## Project Structure

```
.
├── README.md
├── .gitignore
├── ts/                         # TypeScript implementation
│   ├── .env.example
│   ├── package.json
│   ├── tsconfig.json
│   └── src/
│       └── index.ts            # Entry point
└── go/                         # Go implementation
    ├── .env.example
    ├── go.mod
    └── main.go                 # Entry point
```

## Key Dependencies

### TypeScript

| Package | Version | Purpose |
|---------|---------|---------|
| `@google/adk` | ^0.5.0 | Google Agent Development Kit |
| `dotenv` | ^16.0.0 | Environment variable loading |
| `tsx` | ^4.0.0 | TypeScript execution (dev) |

### Go

| Module | Version | Purpose |
|--------|---------|---------|
| `google.golang.org/adk` | v1.0.0 | Google Agent Development Kit |
| `google.golang.org/genai` | v1.51.0 | Google Generative AI types |
| `github.com/modelcontextprotocol/go-sdk` | v1.4.1 | MCP protocol client |
| `github.com/achetronic/adk-utils-go` | v0.10.0 | OpenRouter integration for ADK |
| `github.com/joho/godotenv` | v1.5.1 | Environment variable loading |

## License

Civic Technologies, Inc.
