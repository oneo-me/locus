# MCP access

Enable **Settings → MCP → Enable read-only discovery** after selecting a library. The default Streamable HTTP endpoint is:

```text
http://127.0.0.1:2301/mcp
```

The port is configurable; choose Apply connection after editing it. The endpoint always binds loopback, so only clients on this computer can connect. Disabling the service or changing libraries closes the old listener. Settings displays the real listening address or error. The transport is stateless; clients must not depend on durable server sessions.

The three tools are `list_articles`, `search_articles`, and `resolve_article`. They return note metadata and absolute local file/directory paths. Clients read and edit those paths with their own filesystem tools and therefore need access to the same files. MCP does not transfer complete content, write notes, or run Agents.

Host and Origin checks defend against unrelated browser origins and arbitrary hostnames.

The built-in Agent needs none of this: it always has its own library tools and the authoring skill. Locus installs no skill for external clients; the bundled [skill](../source/resources/skills/locus/SKILL.md) documents the note, attachment, and canvas conventions they should follow.
