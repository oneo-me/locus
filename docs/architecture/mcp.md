# Agent integration

Locus serves two kinds of Agents. The built-in Agent lives in a drawer and brings its own tools; external Agents connect to an optional MCP server. They work independently, and neither starts another terminal or Agent CLI.

## Shared discovery

`internal/discovery` implements listing, search and resolution once for both. Queries read the library from disk each time, so an Agent sees its own edits without waiting for the workspace to refresh.

Results carry real file paths. Agents edit those files with their own tools, which leaves Locus without a write API to secure or reconcile.

## Built-in Agent

`internal/agent` runs `nsgo-agio`'s built-in driver against an OpenAI-compatible API, and `cmd/locus` draws the conversation.

- The runtime starts when the drawer opens, and nothing calls the API until the user sends a message.
- Each runtime belongs to one library; switching libraries closes it.
- Changing the API settings updates the running Agent and keeps its conversation.
- Its library tools run on a private loopback MCP server that requires a token. They also read note bodies, which the external server does not.

The [authoring skill](../../source/resources/skills/locus/SKILL.md) is embedded in the app, but the Agent reads skills from disk. Each start therefore replaces the copy in the data directory, which keeps it matched to the build. Nothing is installed into the library or another Agent's configuration.

## Trust

The library tools are read-only, but the Agent is not. `nsgo-agio`'s driver always gives the model a shell, which starts in the library directory with the user's permissions. The skill tells the Agent to edit notes through it.

Neither the working directory nor the tools' path rules confine that shell. Do not describe the built-in Agent as sandboxed or read-only.

## External MCP

The server is off by default and always binds loopback. It also checks the request's Host and Origin, because a web page in the user's browser can reach loopback addresses too.

It is stateless, so a client keeps working after Locus restarts. Changing the library or applying connection settings replaces the listener, and a failed bind is reported in Settings.

[MCP access](../mcp.md) explains how to connect a client.
