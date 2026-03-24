import 'dotenv/config';
import {
  LlmAgent,
  Runner,
  InMemorySessionService,
  MCPToolset,
  isFinalResponse,
  stringifyContent,
} from '@google/adk';
import type { Content } from '@google/genai';

const civicUrl = requireEnv('CIVIC_URL');
const civicToken = requireEnv('CIVIC_TOKEN');
requireEnv('GOOGLE_GENAI_API_KEY'); // validated by ADK via env

async function main() {
  // --- Civic MCP toolset ---
  const mcpToolset = new MCPToolset({
    type: 'StreamableHTTPConnectionParams',
    url: civicUrl,
    transportOptions: {
      requestInit: {
        headers: { Authorization: `Bearer ${civicToken}` },
      },
    },
  });

  // --- ADK Agent ---
  const agent = new LlmAgent({
    model: 'gemini-2.5-flash',
    name: 'civic_assistant',
    instruction:
      "You are a helpful assistant. Use the available tools when they can help answer the user's question.",
    tools: [mcpToolset],
  });

  // --- Runner + Session ---
  const sessionService = new InMemorySessionService();
  const runner = new Runner({
    appName: 'civic-adk-ref-ts',
    agent,
    sessionService,
  });
  const session = await sessionService.createSession({
    appName: 'civic-adk-ref-ts',
    userId: 'user-1',
  });

  // --- Send message and print response ---
  const message: Content = {
    role: 'user',
    parts: [{ text: 'What tools do you have?' }],
  };

  console.log('Sending: "What tools do you have?"');
  console.log('---');

  for await (const event of runner.runAsync({
    userId: 'user-1',
    sessionId: session.id,
    newMessage: message,
  })) {
    if (isFinalResponse(event)) {
      const text = stringifyContent(event);
      if (text) {
        console.log(text);
      }
    }
  }
}

function requireEnv(key: string): string {
  const value = process.env[key];
  if (!value) {
    console.error(`error: ${key} is required`);
    process.exit(1);
  }
  return value;
}

main().catch((err) => {
  console.error('error:', err);
  process.exit(1);
});
