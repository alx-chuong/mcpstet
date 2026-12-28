# Exporting a tool list

`verify`, `diff`, `snapshot` and `approve` compare files. They never contact a server, so you need to save the
server's `tools/list` result first. The scripts and raw-response recipes also save
the `initialize` result, which holds the server's instructions for the model.
Everything below **starts or contacts the server**, so run it where you would
normally trust it.

## Recommended: the export scripts

`scripts/export.sh` (Linux, macOS and Git Bash) and `scripts/export.ps1` (Windows
PowerShell 5.1 and later) require **Python 3.9 or later** and `scripts/export_replies.py`
alongside the launcher. No Python packages are needed.

The scripts require separate successful JSON-RPC responses with top-level numeric IDs
1 and 2 for `initialize` (protocol version) and `tools/list` (tools array). Notifications do not count. An error,
missing reply or paginated list leaves the previous export intact. The scripts save
the original JSON payloads without reformatting numbers, removing event-stream framing.

A server that runs as a local command:

```sh
scripts/export.sh -o tickets.json -- npx -y @example/tickets-mcp
```

```powershell
.\scripts\export.ps1 -Out tickets.json -Command 'npx -y @example/tickets-mcp'
```

In PowerShell, give the whole command line as one string, quoted the way Windows
quotes arguments: `-Command '"C:\My Servers\server.exe" --flag'`.

A server at an HTTP address:

```sh
scripts/export.sh -o tickets.json -H "Authorization: Bearer $TOKEN" https://mcp.example.com/mcp
```

```powershell
.\scripts\export.ps1 -Out tickets.json -Url https://mcp.example.com/mcp -Header "Authorization: Bearer $env:TOKEN"
```

Leave out the header for a server that needs no token. HTTP needs curl in the shell
script. Both scripts default to 30 seconds. Raise it with `-t` or `-Timeout`.
For CI, copy the launcher and parser together into the repository.

`python scripts/test_export.py` checks local stdio and HTTP fixtures, including JSON
and event streams, on Windows with Git Bash, Windows PowerShell and PowerShell 7.
These checks do not establish compatibility with public servers.

## Without the scripts: save the raw response

These are the steps the scripts automate. Use a POSIX shell. On Windows, Git Bash
works. Both recipes were tested with Git Bash on Windows against seven public HTTP
servers and against local servers built with the official TypeScript and Python
SDKs. Keeping the `initialize` response as well was tested against the four of those
HTTP servers that send instructions, and against `server-everything` 2026.1.26.

### A server that runs as a local command

```sh
{
  echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"export","version":"1"}}}'
  echo '{"jsonrpc":"2.0","method":"notifications/initialized"}'
  echo '{"jsonrpc":"2.0","id":2,"method":"tools/list"}'
  sleep 5
} | <server command> | grep '"id": *[12][,}]' > export.json
```

This keeps exactly what the server sent to both requests. If the server needs longer
to start, raise the `sleep`.

### A server at an HTTP address

```sh
url='<server URL>'
post() {
  curl -fsS -D headers.txt -H 'Content-Type: application/json' \
    -H 'Accept: application/json, text/event-stream' -H 'MCP-Protocol-Version: 2025-11-25' \
    ${session:+-H "Mcp-Session-Id: $session"} --data "$1" "$url"
}
session=
post '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"export","version":"1"}}}' > export.json
session=$(grep -i '^mcp-session-id:' headers.txt | cut -d: -f2- | tr -d ' \r')
post '{"jsonrpc":"2.0","method":"notifications/initialized"}' > /dev/null
post '{"jsonrpc":"2.0","id":2,"method":"tools/list"}' >> export.json
rm headers.txt
```

This also keeps exactly what the server sent to both requests. Most HTTP servers
answer with an event stream (five of the seven tested), and MCPstet reads it as it is. For a server that
needs a token, add `-H "Authorization: Bearer $TOKEN"` to `post`. If curl reports an
HTTP error such as 401, the server refused the request and `export.json` is empty.

### Either recipe, or a script

The file holds two responses, so it is no longer a single JSON document, and a JSON
check such as pre-commit's `check-json` will reject it. MCPstet tells them apart by
content, not by `id`.

An empty or partial file is rejected by MCPstet, not treated as a match. A file with
only the tool list still works, but MCPstet cannot check instructions with it. Once a
baseline records instructions, such a file fails with `removed instructions, not in
the export`.

If the server splits its list into pages, MCPstet says so and refuses the file. Use
Inspector in that case.

## Alternative: MCP Inspector

For servers that need sign-in and servers that page their list.

```sh
npx @modelcontextprotocol/inspector --cli <server command or URL> --method tools/list --output export.json
```

For an HTTP server's URL, add `--transport http`.

Inspector changes the list in two ways, and reports neither (tested with 2.19.0 and
2.20.0):

- **It drops tools that fail its own checks.** A test server sent two tools, one with
  `"annotations": []`. The export held one tool, and Inspector exited 0 without a
  warning. A more lenient client could still load the missing tool.
- **It removes fields it does not know.** For Chrome DevTools MCP it removed
  `annotations.category` from every tool.

So with Inspector, MCPstet can only vouch for what Inspector kept. Inspector also saves
only the tool list, so MCPstet cannot check the server's instructions.

## Either way

- **Use one method per server.** The scripts and the raw recipes save the same
  responses, so switching between them changes nothing that MCPstet compares.
  Inspector saves a different list for the same server, so switching to or from it
  shows up as changes.
- **Use the same credentials and scopes.** A server may list different tools for
  different callers.
- **Use the same arguments and settings, wherever you export.** Some servers write their
  environment into the list. `mcp-server-time` 2026.12.18 puts the local time zone in
  four parameter descriptions and their defaults, so an export made on a CI runner set
  to UTC differs from one made on a laptop in another zone. Pass such settings
  explicitly, here `--local-timezone UTC`.
- **Do not use `>` in Windows PowerShell 5.1.** It writes UTF-16, which MCPstet
  rejects with an explanation. `export.ps1` saves the JSON payloads directly.
