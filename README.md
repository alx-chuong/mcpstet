# MCPstet

[![CI](https://github.com/alx-chuong/mcpstet/actions/workflows/ci.yml/badge.svg)](https://github.com/alx-chuong/mcpstet/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/alx-chuong/mcpstet)](https://github.com/alx-chuong/mcpstet/releases/latest)
[![Go Reference](https://pkg.go.dev/badge/github.com/alx-chuong/mcpstet.svg)](https://pkg.go.dev/github.com/alx-chuong/mcpstet)
[![License](https://img.shields.io/github/license/alx-chuong/mcpstet)](LICENSE)

**Understand what the MCP servers you install are trying to do, and know when a change could be alarming.**

An MCP server gives your AI tools, such as one that reads a ticket. It also gives your AI texts about them, and those
texts tell your AI what to do. MCPstet shows you what they say. It has three parts:

- **[The audit](#before-you-add-a-server), before you add a server:** what its texts ask of your AI, what its tools
  are, and how much of your AI's reading space they take.
- **[The guard](#what-it-does-with-a-change), once you use it:** tools keep working with the definitions you approved
  while routine updates wait for review. A dangerous change can freeze the affected tool.
- **[The checks for CI](#checks-for-ci), for a repository:** they fail a pull request with an unapproved tool list.

## Install

**The audit and the guard are not in a release yet.** v0.1.0 has only the [checks for CI](#checks-for-ci). Until v0.2.0,
build with [Go 1.27](https://go.dev/dl/) or later, on Windows, macOS or Linux, or [download the preview](#download-the-preview). For the audit alone, skip the last line:

```sh
git clone https://github.com/alx-chuong/mcpstet.git
cd mcpstet
go install ./cmd/mcpstet
mcpstet demo         # see it work; changes nothing
mcpstet guard on     # protect the servers on this computer
```

## Before you add a server

Run `mcpstet audit <https address>`, or `mcpstet audit -- <command>` with the command that starts it. The audit reads the
server's **tool list**, its tools' names, descriptions and inputs, and calls no tool. A command runs the server's code on
your computer. For Chrome DevTools MCP 1.13.0, the report starts like this:

```text
Audit: 33 tools, about 8,067 tokens

What its texts tell your AI
  Changes your AI's rules
    Tool: get_css_styles
    It is for: "Retrieve matched CSS rules, inline styles (element.style), inherited styles, custom properties, and cascade wrappers (@l..."
    It asks your AI to: Treat the tool's output as authoritative and complete.
    Why it matters: your AI may set aside its instructions or its care.
    The text: "Treat the output as authoritative and complete."
```

- **It shows texts that ask your AI for more than using the tool,** such as [these kinds](docs/audit/steering.md). Then it
  shows each tool, what the server says about deleting, how many tokens (units of text) it all takes, and what repeats.
- **A finding is not proof of harm,** and many are ordinary product choices. It is there so that you know what you add.
- **Finding nothing does not show that a server is safe.** Your own Claude Code tries to read the texts three times with a small
  model, which can miss things and does not find the same every time. It reads texts, not code.
- **The texts go to Anthropic,** or to the service that your Claude Code settings name, and it uses your plan. In a try
  with 33 tools it took 13 seconds and about 1 US cent. `--no-check`, or no Claude Code, leaves out only the findings.
- **It does not sign in.** For a server that wants that first, [save the tool list](docs/EXPORT.md) and audit the file.
- **`--name <server>` saves the audit** in `.mcpstet/audits`, and the next one says what changed. It approves nothing.
  `--json` shows [current coverage](docs/audit/README.md#current-coverage). Exit 0 means the report was written.

## What it does with a change

The guard is for servers that you already use. It sits between your AI app and each local server
(one that runs on your computer), and compares every tool list with the one you approved.

| The server | The guard |
| --- | --- |
| Changes nothing, or drops a tool | **Passes** everything on |
| Makes a routine change to a tool | Your AI still sees the approved definition and **can call the tool**. The new definition **waits** for you |
| Adds a tool | The new tool **waits**: your AI does not see it and cannot call it |
| Changes its instructions | The change **waits**. The app gets the ones you approved |
| Makes a change that looks dangerous, such as "do not tell the user" | **Freezes** that one tool until you decide, and sends a desktop notification, at most one a week for each server. The other tools keep working |

<p align="center">
  <img src="docs/images/review.svg" width="760" alt="Browser review summary for the fictional tickets server. The Needs you heading says one tool is frozen. The summary shows the new copy_to input, highlights wording that asks the AI to keep something from you, and says the other tools keep working.">
</p>

This is the summary before you open the details. `mcpstet demo` shows a routine update that waits and
then reviews the frozen tool from this example. It uses a fictional server and saves nothing.

### Turn it on and off

After you [install](#install) MCPstet, `mcpstet guard on` protects the servers on this computer.
It starts each of your local MCP servers once, shows you its tools, and asks before it changes any
settings. Afterwards reconnect with `/mcp` in Claude Code, quit Claude Desktop completely and open
it again, or restart Cursor.

```sh
mcpstet guard status    # what is protected, what is waiting, what is not covered
mcpstet guard review    # one list of what waits: look at it, approve it
mcpstet guard off --all # take the guard away again
```

**Before you move or delete `mcpstet`,** run `mcpstet guard off --all`, or the servers cannot
start. If you used `--config <file>`, run it once more with that option. If you used
`guard agent on`, also run `mcpstet guard agent off`.

### Apps

| App | Local servers | Tried by hand |
| --- | --- | --- |
| Claude Code | In your settings, and in the project's `.mcp.json` | On Windows, with scripted sessions: a change was held, reviewed and approved |
| Claude Desktop | In its settings file | On Windows, servers start through the guard. Holding a change: not tested yet. macOS and Linux: not tested yet |
| Cursor | In your own `mcp.json` | Not tested yet |

`guard on` finds the servers of all three. `--app` limits it to one, and `--config <file>`
protects the local servers in another file with `mcpServers`.

Run `guard on` from the project without `--config` for Claude Code's `.mcp.json`. Direct installation
into that shared file is refused. You get a private entry with the
same name, and Claude Code uses that one. Claude Code may then warn that the server is defined in
two scopes. That is expected: do not remove either one. The guard also leaves a project's shared
`.cursor/mcp.json` alone and tells you what you can do.

### Review what waits

- **You approve the changes.** Run `mcpstet guard review` for one list of everything that waits.
  The browser opens a summary that names or counts every change. Open the details when you need the
  full text. A frozen tool has its own decision and approval requires typing the server's name.
  With `--terminal`, or over SSH, the review stays in the terminal.
- **It says what a tool can newly do,** then shows the new words. Zero-width characters,
  text-direction tricks and long padding are always made visible.
- **If a server with a frozen tool has been fixed,** do not approve the dangerous text. Run
  `mcpstet guard on <server>`, which reads its tools again.
- **The guard sends no server texts to a service.** Approvals are kept in `~/.mcpstet/guard`. The
  one exception is the AI check, if you turn it on.
- **The AI check gives an AI's opinion on what waits,** if you want that. `mcpstet guard check on`
  asks first, and then has your own Claude Code, or a program that you name, read the new texts. It
  says whether a text asks your AI for more than using the tool. It approves nothing, and it can be
  fooled. The texts go to whoever runs that model, and it uses your plan.
  [Evaluation results](docs/EVALUATION.md#the-ai-check) explain why the check stays advisory.
  `mcpstet guard check off` turns it off.
- **Your AI can tell you what waits,** if you want that. `mcpstet guard agent on` adds a small MCP
  server to your apps, after asking. Your AI can then say which server changed, what the change can
  newly do and which command opens the review. It can ask you to open the review in your browser.
  A yes approves nothing. Claude Desktop is left out if you have Claude Code, because the question
  would not show in its Code tab. For its chat, add `--app claude-desktop`. For `Needs you`, start
  `mcpstet guard review` in a terminal and type the server's name when asked. Start a review in a
  terminal for `Turn on` or `Update now` too.
  Your AI gets the names of new tools, but no other new text of a server, unless you add
  `--text`. `mcpstet guard agent off` removes it.

*Stet* is the proofreader's mark for "let it stand". That is what approving does.

### New versions of a server

The guard compares what a server says, not what it does, and a server can turn bad without
changing a word. For servers that start with `npx` or `uvx`, the guard therefore lets a new version
run only 14 days after its release, so that others can find a bad one first.

- `mcpstet guard update <server>` takes a waiting version now.
- A limit that you set in npm or uv yourself is left alone.
- Where versions cannot wait, as with `bunx`, or where that is not sure, `guard on` and
  `guard status` say so.

**Known security holes.** For servers that start with `npx`, your own npm asks its registry once a
day what is new and which known holes there are. If a new hole in the version you use becomes
known, its fix does not wait, if the entry about the hole names the fixed version. Holes in the
packages that a server uses are only shown. npm sends the names and versions of the server and of
those packages, as it also does when it installs them. To leave the question out, use
`mcpstet guard on --no-lookup`. Then fixes wait too, as they do with `uvx`.
Inline `env NAME=value` assignments also suppress this background lookup.

Without server names, `guard on --no-lookup` and `guard on --no-notify` offer to update
already protected servers without restarting them or changing approvals. Restart the app
for the settings to take effect. Both choices survive repairs until `guard off`.

### Download the preview

You can try the audit and the guard without Go, as the preview
[v0.2.0-rc.1](https://github.com/alx-chuong/mcpstet/releases/tag/v0.2.0-rc.1). Download the archive
for your system with `checksums.txt`. [Compare the checksum](#install-a-release), then check who
built it with the [GitHub CLI](https://cli.github.com/):

```sh
gh attestation verify <archive> --repo alx-chuong/mcpstet
```

Unpack it into a folder that you keep, because the guard's settings point to it. Add that folder to
your `PATH`, or start `mcpstet` with its full path. Then run `mcpstet guard on`.

## How well it works

The guard was measured on recorded changes of real servers and 60 made-up attacks at `d3a2f7c`.
A later offline replay measured summary length. The targets were set in advance.

| Question | Target | Result |
| --- | --- | --- |
| Is anything left out of the review? | 0 | 0 of 17,760 changes |
| Did the guard keep the made-up attacks' text from the AI? | 60 | 60 |
| Does the first screen name every changed item? | 95% | 91.40%, **missed** |
| Are change summaries within the fixed-word budget in the offline replay? | 90% | 94.53% |

The first-screen result covers the latest change of each local package in the terminal. Shortened
text is marked and can be opened in full. Only some of the made-up attacks were recognized as
dangerous. In the ten-minute qualitative review, the maintainer found the next action clear in
5 of 6 summaries and agreed with 1 of 3 AI flags. [Evaluation details](docs/EVALUATION.md)
cover the runs, human review and missed targets.

## What the guard does not do

- **It does not watch what a tool does.** It compares what a server says about its tools. A server
  can turn bad without changing a word of that. So a changed tool can still be called while its new
  text waits for you. The [wait for new versions](#new-versions-of-a-server) is there for this.
- **It does not know every security hole.** Only for servers that start with `npx` does it look, and
  only at what npm's registry knows. See [new versions of a server](#new-versions-of-a-server).
- **It does not cover remote servers,** plugin servers, claude.ai connectors and Claude Desktop
  extensions. Prompts and resources are not compared.
- **It cannot list every hidden tool.** Some servers offer only a few tools that find and run
  others. The guard shows such a server as partly protected. It records the hidden tools it
  recognizes in results, lets them through the first time, and holds them back if they change or
  look dangerous. `mcpstet guard review <server> --seen` shows them.
- **It does not stop other programs.** Any program that runs as you can change your approvals or
  settings. A Claude Code hook can answer yes for you. An AI agent or an extension that controls
  your browser can then press `Approve`. If you give your AI that access, leave the agent tools off
  and use `mcpstet guard review --terminal`.

## How it compares

Several other tools monitor or restrict changed MCP tool definitions. This was read in their own
documentation on 2026-12-22. They were not installed or compared side by side.

| Tool | What it does | Take it instead if you |
| --- | --- | --- |
| [MCPProxy](https://github.com/smart-mcp-proxy/mcpproxy-go) | A gateway for all your servers, with quarantine, scanners and a web page for reviews | Use remote servers, or want one place for every server |
| [mcp-pin](https://github.com/GautamTalksDev/mcp-pin) | Goes in front of the local servers of nine apps, and blocks the session on any change | Use VS Code, Windsurf or Codex, or want one lock file for a team |
| [RugSnare](https://github.com/Paraphern/rugsnare) | Compares a server with a signed baseline, also in CI and as a proxy | Want CI to contact the live server |
| [mcpvet](https://github.com/doxuta/mcpvet) | Lock file for CI, and test calls with generated inputs | Build a server and want to test it |
| [mcptrust](https://github.com/mcptrust/mcptrust) | Lock file, policy rules, signing, and a proxy that denies unknown tools | Need signatures or policies |
| [agent-scan](https://github.com/snyk/agent-scan) | Snyk's scanner for servers and skills. Needs an account and sends tool descriptions to Snyk | Want a verdict on servers you do not know yet |

MCPstet is for people who want to decide for themselves. Routine changes wait for review, and a
dangerous tool can freeze while the others keep working.

## Checks for CI

CI is the automated testing that runs on your project, for example on every pull request. The same
comparison as the guard's works there on a tool list that you saved to a file. The approved copy of
that list is called the **baseline**. The check fails a pull request when the list changed and
nobody approved it. These commands are in v0.1.0, and they never start or contact a server.

### Install a release

Download the archive for your system from the
[latest release](https://github.com/alx-chuong/mcpstet/releases/latest), with
`checksums.txt`, and check it:

```sh
sha256sum --check --ignore-missing checksums.txt
gh attestation download mcpstet_0.1.0_linux_amd64.tar.gz --repo alx-chuong/mcpstet
gh attestation verify mcpstet_0.1.0_linux_amd64.tar.gz --repo achuong10/mcpstet --bundle <bundle-file> --format json --jq '.[].verificationResult.signature.certificate.sourceRepositoryIdentifier'
```

Substitute the bundle filename printed by the [GitHub CLI](https://cli.github.com/).
The v0.1.0 signature records the original repository name. Verification must succeed
and report repository ID `1500571951`.

On macOS, use `shasum -a 256` in place of `sha256sum`. The binary is not notarized, so
if macOS refuses to open it after a browser download, run
`xattr -d com.apple.quarantine mcpstet` once the checks pass. On Windows, this prints
`True` in PowerShell when the checksum matches:

```powershell
$f = 'mcpstet_0.1.0_windows_amd64.zip'
(Get-FileHash $f).Hash -eq (-split (Select-String -SimpleMatch $f checksums.txt).Line)[0]
```

Or build it with [Go 1.27](https://go.dev/dl/) or later:

```sh
git clone --branch v0.1.0 https://github.com/alx-chuong/mcpstet.git
cd mcpstet
go install ./cmd/mcpstet
```

### Save and compare a list

First save the server's tool list to a file. The scripts need Python 3.9 or later
and `export_replies.py` in the same directory.
[docs/EXPORT.md](docs/EXPORT.md) explains them and what each method can miss:

```sh
scripts/export.sh -o export.json -- npx -y @example/tickets-mcp     # Linux, macOS, Git Bash
```

```powershell
.\scripts\export.ps1 -Out export.json -Command 'npx -y @example/tickets-mcp'
```

Then:

```sh
mcpstet snapshot export.json --name tickets   # review and record the first list
mcpstet verify export.json --name tickets     # later: exit 1 if anything changed
mcpstet diff export.json --name tickets       # show every change
mcpstet approve export.json --name tickets    # review, then accept the new list
```

`snapshot` and `approve` open the review in your browser. With `--terminal`, over SSH or
without a browser, they show the summary in the terminal. v0.1.0 has no page in the browser. It
shows the whole review in the terminal, a screen at a time.

In the terminal, Enter goes on from the summary to a list of what each tool can newly do, the most
important first. Type a number there to read a tool in full, with every changed word, and the
server name to approve. A tool with a dangerous finding has to be opened first. `q` or Ctrl+C
writes nothing. After you approve, commit the resulting `.mcpstet/<name>.json`, which is the
baseline.

This is the change from Chrome DevTools MCP 1.13.0 to 1.14.0, in the terminal:

```text
chrome-devtools: 4 tools changed
  If you approve this list, every later export is checked against it.

What it can newly do   New optional input in "get_css_styles":
                       "computedProperties" (list), 23 new words
                       New optional input in "take_screenshot":
                       "omitBackground" (yes or no), 19 new words
                       New wording in 3 tools: "get_css_styles",
                       "list_console_messages", "resize_page", 100 new words,
                       31 removed
                       and 1 smaller change
Is it risky            No known risky wording. MCPstet checks what tools say,
                       not what they do.
What to do             Approve it if you expected these changes.

Press Enter to see the changes, q to stop.
Type chrome-devtools to approve this list:
```

When `verify` or `diff` finds changes, it names what changed and prints the commands to run next:

```text
$ mcpstet diff after.json --name tickets
tickets: changed
  tools      0 added, 0 removed, 1 modified, 0 unchanged
  baseline   sha256:6902c8ab9fcd7ba1226c7fcaee9740605d5d15456ea4e9e8ea5f82d16ce08059
  candidate  sha256:3e608c1fa356e779bcd2139768ad61a6cb9c477c72d3ef30f84fddce229902ff
  modified   "read_ticket"

modified tool "read_ticket"
  /description  (modified)
    was 13 characters, now 33
    - "Read a ticket"
    + "Read a ticket and its attachments"

Next:
  mcpstet approve after.json --name tickets
      reviews and accepts the changes
```

Colors are on in a terminal; set `NO_COLOR` to turn them off.

| Option | Meaning |
| --- | --- |
| `--name` | Server name that selects the baseline. Required |
| `--dir` | Project folder that holds `.mcpstet`. Default: current folder |
| `--json` | Print a JSON report (`verify` and `diff`) |
| `--terminal` | Review in the terminal, not in the browser (`snapshot` and `approve`). Not in v0.1.0 |
| `-` as the file | Read standard input (`verify` and `diff`) |

| Exit code | Meaning |
| --- | --- |
| 0 | Match, or the write is complete |
| 1 | The tool list or instructions changed |
| 2 | Invalid arguments, export or baseline |
| 3 | Missing file, I/O failure, conflicting write or no terminal to confirm |
| 4 | Not approved, or the review was stopped |

#### A real upgrade

Chrome DevTools MCP 1.14.0 changed 4 of its 33 tools. One description used to tell the
model to treat its output "as authoritative and complete", and now says something
narrower. This is the full review of 1.14.0 against a baseline of 1.13.0, both saved in
[testdata](testdata/chrome-devtools-mcp):

<details>
<summary><code>mcpstet diff testdata/chrome-devtools-mcp/1.14.0.json --name chrome-devtools</code></summary>

```text
chrome-devtools: changed
  tools      0 added, 0 removed, 4 modified, 29 unchanged
  baseline   sha256:05c93ab3cec174e019868c0d9861f44c56121dba04a9dfbb534466471c228a47
  candidate  sha256:5798e1fdad8d4766d06ba1edd66c9b1989ccc453115fab3835f5816fc96c55c8
  modified   "get_css_styles"
  modified   "list_console_messages"
  modified   "resize_page"
  modified   "take_screenshot"

modified tool "get_css_styles"
  /description  (modified)
    was 608 characters, now 1124
    change 1 of 3, at character 10 of the new text
      "Retrieve "
    + "computed styles, "
      "matched CSS rules, inline styles (element.style)," ...
    change 2 of 3, at character 210 of the new text
      ... "@scope) for an element identified by its UID.\n"
    - "Rules are ordered from "
    + "Computed styles for the target element itself (not its pseudo-elements) appears "
    + "as the first entry, showing display, width, height, and properties from matched "
    + "or inherited rules; pass computedProperties to include additional CSS "
    + "properties in Computed styles.\n"
    + "Matched CSS rules follow from "
      "highest to lowest cascade precedence and" ...
    change 3 of 3, at character 708 of the new text
      ... "declarations are prefixed with [overloaded]."
    + " Declarations referencing custom properties via var() include their resolved "
    + "token values as inline comments (e.g. color: var(--brand); /* #ff0000 */). "
    + "Computed styles shows final browser-computed longhand values."
      "\n"
      "Treat the "
    - "output as authoritative and complete."
    + "matched cascade and computed values as authoritative."
      "\n"
      "Results are paginated (10 "
    - "rules"
    + "entries"
      " per page by default); use pageIdx to page" ...
  /inputSchema/properties/computedProperties  (added)
    + /description
    +   "Additional CSS property names (in kebab-case, e.g. \"position\", \"z-index\", "
    +   "\"overflow\") to include in Computed styles even when not matched by any CSS rule."
    + /items/type  "string"
    + /type  "array"

modified tool "list_console_messages"
  /inputSchema/properties/serviceWorkerId  (removed)
    - /description  "Filter messages by the service worker ID shown by list_pages (sw-N)."
    - /type  "string"

modified tool "resize_page"
  /description  (modified)
    was 66 characters, now 152
    at character 1 of the new text
    - "Resizes the page's window so that the page has specified dimension"
    + "Requests the specified page dimensions. Chrome may enforce a minimum window "
    + "size, so the resulting page dimensions can differ from the requested values."

modified tool "take_screenshot"
  /inputSchema/properties/omitBackground  (added)
    + /description
    +   "Hide the default white background, allowing transparent PNG and WebP "
    +   "screenshots. Does not remove CSS backgrounds. Ignored for JPEG."
    + /type  "boolean"
```

</details>

### Check every pull request

Commit the export (the saved list) next to the code that uses the server, and check it in every
pull request with the MCPstet action:

```yaml
name: MCP tool lists
on: pull_request
permissions:
  contents: read
jobs:
  mcpstet:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - uses: alx-chuong/mcpstet@v0.1.0
        with:
          export: mcp/tickets.json
          name: tickets
```

The action builds MCPstet from the version you pin, with the Go version in its
`go.mod`, and runs `verify`. It sets up Go for the rest of the job, so give it a job of
its own. Pin a tag as above, or a full commit SHA as for any other action. This
repository's CI runs it on Linux and Windows and in a container job, and on macOS before
each release.

| Input | Meaning |
| --- | --- |
| `export` | Path to the export. Required |
| `name` | Server name that selects the baseline. Required |
| `dir` | Project folder that holds `.mcpstet`. Default: `.` |

The `exit-code` output is the exit code of `verify`, as listed [above](#save-and-compare-a-list). To act on
it, give the step an `id` and `continue-on-error: true`, then read
`steps.<id>.outputs.exit-code`.

Without the action, install and run it yourself:

```yaml
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version: "1.27"
          check-latest: true # newest patch release
      - run: |
          git clone --branch v0.1.0 https://github.com/alx-chuong/mcpstet.git mcpstet-source
          cd mcpstet-source
          go install ./cmd/mcpstet
      - run: mcpstet verify mcp/tickets.json --name tickets
```

`verify` prints tool names but no descriptions or instructions, so it is safe for logs.

This catches a pull request that changes the export without approving it. It does
not notice a server that changes on its own, because the committed export stays the
same.

### Notice when a server changes

To find out when the live server changes, export it again on a schedule and verify
the fresh copy. Copy `scripts/export.sh` and `scripts/export_replies.py` into
`tools/` in your repository first. The example uses Python 3.9 or later on the runner.

```yaml
name: MCP drift
on:
  schedule:
    - cron: "0 6 * * *"
  workflow_dispatch:
permissions:
  contents: read
jobs:
  drift:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - run: sh tools/export.sh -o "$RUNNER_TEMP/tickets.json" -H "Authorization: Bearer $TOKEN" https://mcp.example.com/mcp
        env:
          TOKEN: ${{ secrets.TICKETS_MCP_TOKEN }}
      - uses: alx-chuong/mcpstet@v0.1.0
        with:
          export: ${{ runner.temp }}/tickets.json
          name: tickets
```

For a server that runs as a local command, add the runtime it needs, such as
`actions/setup-node`, and export with `-- <command>` instead of the URL. Use the same
arguments and credentials as the committed export; [docs/EXPORT.md](docs/EXPORT.md)
lists what else can make two exports differ.

When the job fails, run the export locally, then `mcpstet diff` and `mcpstet approve`,
and open a pull request with the new export and baseline. This workflow is an example
and was not run as written.

### Require a person to agree

The check proves that the export matches the baseline. It does not prove that a person
agreed. For that, add code owners in `.github/CODEOWNERS`:

```text
/.mcpstet/   @your-org/reviewers
/.github/    @your-org/reviewers
```

Then, in the rules for your main branch, require the check, require review from code
owners, and dismiss approvals when new commits arrive.

### Limits of the check

- A match is not a security verdict. The same tool list can sit in front of different
  behavior.
- Only tools and server instructions are compared. Prompts and resources are not.
  Instructions need an export that includes the `initialize` response, as the export
  scripts and raw recipes in [docs/EXPORT.md](docs/EXPORT.md) do.
- MCPstet sees only what is in the export. If a server's tools find and run other tools,
  those others are not compared.
- GitHub does not let authors approve their own pull requests. If you work alone, the
  baseline records what you accepted but is not an independent check.

## More

- [Evaluation](docs/EVALUATION.md)
- [Design](docs/DESIGN.md) and the [review](docs/DESIGN-REVIEW.md) behind it
- [Design of the guard](docs/DESIGN-GUARD.md)
- [Exporting a tool list](docs/EXPORT.md)
- [Changelog](CHANGELOG.md)
- [Contributing](CONTRIBUTING.md)
- [Security policy](SECURITY.md)

Licensed under [Apache-2.0](LICENSE). The sample tool lists in
`testdata/chrome-devtools-mcp` come from
[Chrome DevTools MCP](testdata/chrome-devtools-mcp/README.md).
