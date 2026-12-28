# Audit a server directly | Design

Status: decided by the maintainer and built on 2026-12-27.
Uses: [the audit](README.md), `internal/guard` (`Reader`), `internal/remote`

An audit needed a saved tool list. Now MCPstet can be pointed at the server and reads the list itself:

```text
mcpstet audit https://mcp.example.com/mcp            a server at a web address
mcpstet audit -- npx -y @example/tickets-mcp         a command that starts a server
mcpstet audit export.json                            a saved list, as before
```

It asks for the tool list and the server's instructions. It calls no tool.

- **A command runs on your computer,** with everything it can reach there, as it would after you add the server. The audit says so before it starts it. There is no container.
- **A web address** must start with `https://`, except on this computer. Redirects are not followed. A server that wants a sign-in is not read: save its list and audit the file. On 2026-12-27, 14 of 20 well-known remote servers wanted one.
- **Limits:** 120 seconds, or what `--timeout` says, 64 MiB and 200 pages.
- **Diagnostics omit** command arguments, server stderr and the query string of a URL. Review the server's own tool texts before sharing a report.
- The local reader counts tool list replies across retries against the same 200-page and 64 MiB budget. An incomplete list is refused. [Current coverage](README.md#current-coverage) describes failed model readings.
- **A server can see that MCPstet is asking,** and list other tools for another app.
- `verify`, `diff`, `snapshot` and `approve` still never start or contact a server. `TestImportRules` keeps that so.

Tried on two servers of the maintainer's own. One was read both ways, started by a command and at an address on this computer, and gave the same hash. No server on the internet was read with it.

## Turned down

The first proposal had a container for local packages, a key or a sign-in in the browser for remote servers, and a listener for what a package tries to reach. The maintainer chose the simple way on 2026-12-27.
