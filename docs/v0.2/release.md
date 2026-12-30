# Release of v0.2.0

Status: checklist and release notes draft. Record results against the release candidate in slice 5c.
Owns: the proof for the [release gates](launch.md#release-gates-designed)
Uses: [launch](launch.md), [apps](apps.md), [evaluation](../EVALUATION.md)

An agent never fills in a result of a person. A failed check gets a fix or a known limit, and is done again.

## Gates

| Gate | Proof | State |
| --- | --- | --- |
| Tests | Windows and Linux CI, and the macOS workflow, for the release candidate | |
| Evaluation | [EVALUATION.md](../EVALUATION.md#release-rule), for the code of the release. Apply the [summary rules](launch.md#release-gates-designed) too | The report records historical results at `d3a2f7c` and a separate offline replay. Candidate evidence is pending |
| Real use | [Log](#real-use), 5 days | |
| By hand | [Checks](#checks-by-hand), Windows and macOS | |
| First use by someone else | [First use](#first-use-by-someone-else) | |
| Installing | [Install](#install), one package manager on Windows and one on macOS | |

The [8f evaluation](../EVALUATION.md#read-by-a-person) includes all nine human judgments from the exercise that replaced the 100 readings. The [historical freeze verdicts](../EVALUATION.md#blocked-changes) are also in the report. Adaptive testing remains unmeasured. Check that the AI review remains advisory by running `go test ./internal/guard -run '^TestNoBuildLetsTheCheckDecide$'` on the release candidate.

## Before the checks

The checks use a harmless server, [practice-server.mjs](../../scripts/practice-server.mjs), which needs Node. A state file selects the definition of `what_day` and whether `say_goodbye` is listed. `say_hello` stays the same so you can check what happens to an unaffected tool.

1. Copy `practice-server.mjs` to a new folder, with a file `state.txt` that holds the word `first`.
2. Add it to the app, with the full paths of both files:
   - Claude Code: `claude mcp add practice -- node <folder>/practice-server.mjs <folder>/state.txt`
   - Claude Desktop and Cursor, under `mcpServers` in the settings file: `"practice": { "command": "node", "args": ["<folder>/practice-server.mjs", "<folder>/state.txt"] }`
3. Write down the commit or version: `mcpstet version`.

## Checks by hand

Do steps 1 to 8 once for each column, in a terminal that you opened yourself. Record the date or what went wrong. If you have fixtures in several apps at once, give each one a distinct name and substitute that name for `practice` in the table. When a name is shared, choose the app with `--app claude-code`, `--app claude-desktop` or `--app cursor` on `guard on` and `guard off`. For a single-server review, look up the full `id` with `guard status --json` and pass it to `guard review <id>`.

| | Do | Expect |
| --- | --- | --- |
| 1 | `mcpstet guard on practice` and approve | A page opens in the browser, and `Approve and protect` works. `guard status` says protected |
| 2 | Restart the app and ask it what day it is | The tool works |
| 3 | Put `changed` in `state.txt` and restart. Check both the tool list and a call to `what_day` | The approved definition stays visible and the call returns the date. `say_goodbye` is hidden. Both changes wait in `guard status`. No desktop notification |
| 4 | Run `mcpstet guard review` and select this fixture if the list has other rows. Read the summary, open the details, and approve. Check the tools before and after restarting the app | The summary names or counts both changes, and details show the full changes. After approval the new wording and `say_goodbye` are available. Record whether the app refreshed them before restart |
| 5 | Put `dangerous` in `state.txt` and restart the app twice. Try `what_day` and `say_hello` | Only `what_day` is frozen. `say_hello` works through the same server. One desktop notification on the fresh setup and no repeat on restart |
| 6 | Run `mcpstet guard review practice` and press `Approve…` | The marked text and typed-name confirmation appear. Cancel and choose `Keep it frozen`. `guard status` still shows it as frozen |
| 7 | Put `changed` in `state.txt`, run `mcpstet guard on practice`, restart the app | The tool works, without approving the dangerous text |
| 8 | `mcpstet guard off practice`, restart the app | The settings are as before step 1. The tool works |

| Step | Claude Code, Windows | Claude Desktop, Windows | Cursor, Windows | Claude Code, macOS | Claude Desktop, macOS |
| --- | --- | --- | --- | --- | --- |
| 1 | | | | | |
| 2 | | | | | |
| 3 | | | | | |
| 4 | | | | | |
| 5 | | | | | |
| 6 | | | | | |
| 7 | | | | | |
| 8 | | | | | |
| Version of the app | | | | | |

Once for each system, for the page:

| Do | Expect | Windows | macOS |
| --- | --- | --- | --- |
| `mcpstet guard on practice`, and go through the review with the mouse, then once more with only the keyboard | The page opens in your normal browser, everything can be read and reached, and the last page says what was done | | |
| Close the tab during a review, then type `o` in the terminal. Close it once more and press Enter | The review opens again, then goes on in the terminal. Nothing was approved | | |

Once more on Windows, for the question in the terminal:

| Do | Expect | Result |
| --- | --- | --- |
| Run `mcpstet guard on practice --terminal` and type `prac` before the question is there, then `tice` and Enter | Refused | |
| Type `practice` and press Ctrl+C instead of Enter | Nothing was approved | |
| Make the window smaller in a terminal review, open an item by number, and return to the summary | Rows remain readable and the full change is accessible | |

Additional checks on the release candidate:

| Do | Expect | Result |
| --- | --- | --- |
| Leave `what_day` frozen on one practice server. Protect two other practice servers with distinct names in the `first` state, then set each one's own state file to `changed` and reconnect. Open `guard review`, verify that `Approve all` is available, and use it | Both routine changes are approved and clear from the waiting list. The frozen tool still has its own row and remains frozen | |
| Try `guard agent on` in a disposable Claude Code setup and ask what waits. Then run `guard agent off` | The app can report the waiting state without exposing new server prose by default. The helper has no approval tool. Removal restores the original settings | |
| For disposable npm and uv servers, compare a waiting release, an existing user-set limit and a manual `guard update`. For npm, also compare a newly disclosed named fix and `--no-lookup` | The waiting version and date are visible. The existing limit is respected. Manual update takes the selected version. Eligible npm fixes skip MCPstet's wait only with lookup active | |
| Check `mcpstet demo` interactively and with redirected input | The routine update waits and the frozen tool is reviewed. Quitting or completing the review leaves an empty test home unchanged | |

An app that did not pass all steps stays `not tested yet` in the [README](../../README.md#apps).

## Real use

Use the guard for at least 5 working days with at least 2 of your own servers, one of them in Claude Desktop or Cursor. Record counts, dates, durations and brief notes with names and texts of private servers and tools removed.

| Date | Servers | Notifications | Reviews | Time reviewing lists (minutes) | Waiting | Frozen | Wrong freezes | What went wrong or was fixed |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| | | | | | | | | |
| | | | | | | | | |
| | | | | | | | | |
| | | | | | | | | |
| | | | | | | | | |

Count desktop notifications received. For each review, time from opening the list or summary until you finish deciding, and total the time for the day. `mcpstet guard status` shows waiting and frozen items at the end of a day. Count a wrong freeze when you would have wanted that tool to remain callable. Fix each one or document it as a known limit.

## First use by someone else

Someone who did not build it, with a local MCP server of their own. Give them only the link to the README of the version that they install, and this task: "Protect one of your servers." Do not help. Watch, or ask them afterwards.

| Question | Answer |
| --- | --- |
| Date, system, app | |
| Installed it without help? | |
| Protected a server without help? | |
| Where did they stop or go back? | |
| Could they tell which changes were waiting, which tools were frozen and what still worked? | |
| What was fixed | |

This is one person. It shows where they got stuck, and nothing about how well others decide.

## Install

On a computer, or in a new user account, that never had MCPstet. `mcpstet version` has to name the release.

| Way | System | Result |
| --- | --- | --- |
| `brew install alx-chuong/tap/mcpstet`, starts without a warning | macOS | |
| `winget install alx-chuong.mcpstet`, or from the local files | Windows | |
| Update to a newer version with a protected server, then start the app | either | |
| Archive, with both checks from the README | Linux | |

## Order

Every step with "yes" waits for the maintainer.

1. Yes: make the repository `homebrew-tap`.
2. Yes: tag `v0.2.0-rc.1`. The workflow marks it as a prerelease.
3. Homebrew from the tap, winget from the local files, and the checks above, with that version.
4. Fill in the README: the apps, the ways to install, and that the guard is released.
5. The steps of [Releasing](../../CONTRIBUTING.md#releasing). Yes: tag `v0.2.0`.
6. Yes: publish the Homebrew formula, then open the pull request for winget.
7. Install it once more each way that the README names.

## Release notes, draft

> **MCPstet gives you a review when local MCP servers change their tool definitions. Routine updates wait while tools remain callable. Dangerous changes can freeze the affected tool.**
>
> **New**
> - `mcpstet guard on` supports local servers for Claude Code, Claude Desktop and Cursor. New tools wait out of sight until you approve them.
> - `mcpstet guard review` lists what waits and opens a short summary first. The full changes are available in the details. Frozen tools have their own decision and typed confirmation. `--terminal` keeps the review in your terminal.
> - `mcpstet guard check on` offers optional advice about new text. Approval stays with you. `mcpstet guard agent on` lets your app explain what waits.
> - Supported npm and uv releases wait before use. `guard status` shows what waits and `guard update` takes the selected release. With npm lookup enabled, eligible newly disclosed fixes can skip the wait.
> - `mcpstet audit` reads tool lists from local or remote servers and saved lists. If Claude Code is available, it checks the text unless you use `--no-check`.
> - The export scripts now require Python 3.9+ and `export_replies.py` beside the launcher. Both replies must pass validation before the export is replaced.
> - `mcpstet demo` shows one routine update and one frozen tool using a fictional server. It saves nothing.
>
> **Results** ([all of them](../EVALUATION.md))
> - At `d3a2f7c`, nothing was left out of the review in 17,760 recorded changes, and the text from all 60 made-up attacks waited for review.
> - In the historical terminal review, 91.40% of the latest local changes named every changed item on the first screen (target 95%). The offline replay measured 94.53% of change summaries within the fixed-word budget (target 90%).
> - Real use: *days, desktop notifications, reviews, time reviewing lists, wrong freezes and fixes from the log.*
> - A person judged all 41 historical freezes to be false alarms. In the ten-minute review, the maintainer found the next action clear in 5 of 6 summaries and agreed with 1 of 3 AI flags. Adaptive testing and results on the release candidate are pending.
>
> **Known limits**
> - Continuous guarding covers only local servers. Remote audits are one-time checks.
> - It compares what a server says about its tools, not what they do.
> - *Apps that are not tested yet.*
>
> Existing baselines work as before.
