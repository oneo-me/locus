# Agent integration

Locus separates two Agent capabilities: a built-in OpenAI-compatible Agent drawer that carries its own skill and library tools, and an optional read-only MCP server for external Agents. Neither launches an external terminal or Agent CLI, and enabling MCP does not start the built-in Agent.

## Built-in Agent

`internal/agent` hosts a minimal OpenAI-compatible Agent using `nsgo-agio`'s built-in Chat API driver, while `cmd/locus` renders the right-hand Agent drawer with `nsgo-agio/chatview` and NSGo's chat components. Settings → Agents exposes only `API URL` (defaulting to `https://api.openai.com/v1`), `API Key`, and `Model`.

The runtime initializes lazily on the first open of the Agent drawer when a library is open and both `API Key` and `Model` are configured. No upstream API call or model session runs on startup or until the user sends a message. Conversation sessions persist under `~/.locus/agent-sessions/`.

Each runtime binds to the active library root and hands `nsgo-agio` everything the Agent needs for its sessions alone: the bundled authoring skill and a dedicated loopback MCP tool server. Nothing is installed into the library, a global skill directory, or another client's configuration. The tool server exposes four read-only tools: `list_articles`, `search_articles`, `resolve_article`, and `read_article`. Every tool delegates to `internal/discovery` and `internal/library`'s rooted filesystem boundaries.

The skill in `source/resources/skills/locus/` is embedded in the Go binary, but the Agent reads skills from disk, so each runtime start replaces the copy under `~/.locus/agent-skills/`. That keeps it matched to the running build and lets the Agent open the skill's reference files on demand; edits to the copy do not survive.

Editing Agent settings updates the active runtime's model configuration in place without losing the open conversation. Switching libraries or quitting closes the runtime and shuts down its loopback MCP server.

## External MCP discovery

`internal/discovery` provides an optional, disabled-by-default MCP server for external Agents using the official Go MCP SDK over stateless Streamable HTTP at `/mcp`. It always binds loopback (`127.0.0.1:<port>`, default `2301`), keeping the endpoint local to the machine.

The server exposes only `list_articles`, `resolve_article`, and `search_articles`, returning navigation paths and real absolute file or directory paths. Organizing directories carry no body file. Because MCP has no write tools or content-transfer endpoints, external clients inspect and edit notes with their own filesystem tools.

HTTP requests enforce bounded sizes, Host validation limited to localhost/loopback addresses, SDK localhost protection, and no wildcard CORS policy. Disabling MCP, switching libraries, or applying a new port closes the previous listener before starting a new one, surfacing bind failures in Settings.

## Verification

Unit tests cover built-in Agent runtime lifecycle, config updates, the skill and tools offered to the model, rooted `read_article` and discovery tools, and drawer UI states (unconfigured, error, ready, new conversation) using fake HTTP/backend fixtures without contacting live APIs. Discovery tests cover pagination, search, real MCP client calls, and Host/Origin rejection.

Live OpenAI-compatible endpoint compatibility and external Agent workflows require manual verification. See [MCP access](../mcp.md) for client setup and [Development checks](../build.md#development-checks) for automated commands.
