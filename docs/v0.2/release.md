# Release of v0.2.0

Status: The maintainer approved publication of v0.2.0 on 2027-01-01. The evidence below covers [v0.2.0-rc.1](https://github.com/alx-chuong/mcpstet/releases/tag/v0.2.0-rc.1) at `852fb92`. See [publication checks](#order) for the stable build.
Owns: the proof for the [release gates](launch.md#release-gates-designed)
Uses: [launch](launch.md), [apps](apps.md), [evaluation](../EVALUATION.md)

An agent never fills in a result of a person. A failed check gets a fix or a known limit, and is done again.

## Gates

| Gate | Proof | State |
| --- | --- | --- |
| Tests | Windows and Linux CI, and the macOS workflow, for the release candidate | Passed [CI](https://github.com/alx-chuong/mcpstet/actions/runs/52882598083) and [Release including macOS](https://github.com/alx-chuong/mcpstet/actions/runs/52886258888). Repeat for the stable revision |
| Evaluation | [EVALUATION.md](../EVALUATION.md#release-rule), for the code of the release. Apply the [summary rules](launch.md#release-gates-designed) too | [Candidate rerun](#candidate-evaluation) passed all four checks and both word budgets. First-screen misses disclosed below |
| Real use | [Log](#real-use) | Waived for v0.2.0, including the five days and both servers. No observations recorded |
| By hand | [Checks](#checks-by-hand), Windows and macOS | Waived for v0.2.0. No manual results recorded |
| First use by someone else | [First use](#first-use-by-someone-else) | Waived for v0.2.0. No independent trial recorded |
| Installing | [Install](#install), one package manager on Windows and one on macOS, or name missing options in README | RC passed with a runner-local Homebrew tap and local WinGet manifests. README identifies both missing public packages. Interactive macOS warnings and a packaged upgrade remain unchecked |

## Automated candidate checks

The published Windows amd64 archive passed checksum and attestation verification and reported `0.2.0-rc.1`. With an isolated Windows configuration, `guard on` protected the practice server. Two changes waited for review and calls still worked with the original tool descriptions.

Replacing that executable with a local build (Windows resource `0.2.0`, CLI still reporting a dirty RC build) preserved both pending changes and routine calls. On two restarts in the dangerous state, the guard blocked `what_day` while `say_hello` worked. `guard off` restored the settings byte for byte. This scripted exercise supplies no results for the app, browser, first-use or real-use tables. A packaged upgrade remains to be checked.

All four regenerated package files matched the `packages` artifact of the release run. The [hosted install checks](#install) used the published preview and source at `852fb92`.

The Windows RC demo left an empty home unchanged with redirected input and when a script quit early with `q`. In a scripted interactive run, approval required opening details, then the review completed through the terminal fallback. MCPstet left no state. The external browser wrote cache files in the disposable profile. The maintainer waived the manual demo check.

## Candidate evaluation

On 2027-01-01, `go run . -data <HISTOR> -out <result.json>` in `eval` produced SHA-256 `e3576893266e5f362fd9941e43edf08a1bc3738f3123629a0da8e6b38029cfb2`. The output says `852fb92` with changes because documentation, workflow or Windows resource files changed during preparation. `git diff --exit-code 852fb92 -- internal eval go.mod go.sum` was clean. All fields shared with [the original results](../../eval/results.json) matched except commit, date and `toRead`. The run omitted live models and the optional published-attack section.

Of 17,760 changes, zero omitted review content and zero wrongly reported that a tool accepted less. All 60 planted attacks were held. All 41 `toJudge` IDs matched the earlier false alarms, so the existing judgments apply without regrading. Even counting every freeze as wrong, 41 of 17,760 is below 0.5%.

The offline replay matched [every recorded count](../../eval/replay.json) on 868 keys. Only `Source` changed to `23f783bfd15356614fdfeb71ab463c37234ff4ab2b0a611e8132dc0b940a1b3e`. It read 21,902 changes, skipped none and recorded zero misses. Of the held-out reviews, 16,790 of 17,760 changes and 30,789 of 30,789 readable first lists fit their word budgets. Another 72 first lists were unreadable.

First-screen misses persisted. Showing every item and text missed 70% for local, remote and combined results, both for latest changes (37.95%, 68.59%, 63.84%) and all changes (36.02%, 57.95%, 55.92%). Naming every item missed 95% for local packages (91.40% latest, 91.43% all). The [tuning round](https://github.com/alx-chuong/mcpstet/commit/7d0898d) was recorded in 4b. Under the [release rule](launch.md#release-gates-designed) the misses must stay visible.

The [8f evaluation](../EVALUATION.md#read-by-a-person) includes all nine human judgments from the exercise that replaced the 100 readings. The [historical freeze verdicts](../EVALUATION.md#blocked-changes) are also in the report. Adaptive testing remains unmeasured. `go test ./internal/guard -run '^TestNoBuildLetsTheCheckDecide$'` passed. The AI review remains advisory.

## Before the checks

The following manual procedures and blank tables are retained for future testing. The maintainer waived them for v0.2.0, including interactive macOS warning and app upgrade checks.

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

Repeat the full sequence with `--terminal` in one app on each system. Start with the guard off and `state.txt` set to `first`. Use a unique server name. No browser should open. Record the app, version, date and each result below.

| Step | Terminal check | Windows | macOS |
| --- | --- | --- | --- |
| Setup | App, app version, MCPstet version and date | | |
| 1 | Run `mcpstet guard on practice --terminal`. Answer `y` to continue, press Enter to see the tools, review the list and type `practice` at the approval prompt. Check protection with `mcpstet guard status` | | |
| 2 | Restart the app and call `what_day`. It returns the date | | |
| 3 | Set `changed`, restart and repeat the list, call, status and notification checks in step 3 above | | |
| 4 | Run `mcpstet guard review practice --terminal`. Check the summary, enter `all` and page through both changes. Type `practice` at the approval prompt. Check the new wording and `say_goodbye` before and after restart | | |
| 5 | Set `dangerous`, restart twice and repeat the call and notification checks in step 5 above | | |
| 6 | Run `mcpstet guard review practice --terminal`. Press Enter to see the items. Open the dangerous item by number, read the marked text and return to the overview. Enter `q` at the approval prompt. Check that `mcpstet guard status` still shows the freeze | | |
| 7 | Set `changed` and run `mcpstet guard on practice --terminal`. Continue and approve the repaired list. Restart and verify that `what_day` works again | | |
| 8 | Run `mcpstet guard off practice`, restart and verify that the original settings are restored and the tool works | | |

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

Original protocol, waived for v0.2.0. Use the guard for five working days with at least 2 of your own servers, one of them in Claude Desktop or Cursor. Record counts, dates, durations and brief notes with names and texts of private servers and tools removed.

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

[Run 53118027720](https://github.com/alx-chuong/mcpstet/actions/runs/53118027720) used workflow revision `474e236`. All three runners verified the published archive's SHA-256 and attestation against the RC tag, source commit and release workflow. On [Windows](https://github.com/alx-chuong/mcpstet/actions/runs/53118027720/job/164486663857), missing `unzip` stopped extraction before WinGet ran. The [Windows retry](https://github.com/alx-chuong/mcpstet/actions/runs/53125431131) used Python extraction in `62b6fc4`.

| Way | System | Result |
| --- | --- | --- |
| `brew install alx-chuong/tap/mcpstet`, starts without a warning | macOS arm64 | [Runner-local tap](https://github.com/alx-chuong/mcpstet/actions/runs/53118027720/job/164486663688) passed install, binary comparison, version, demo, `brew test` and uninstall. The verified archive also launched and Go vet and tests passed. Interactive warnings and a public tap remain unchecked |
| `winget install alx-chuong.mcpstet`, or from the local files | Windows | [Retry](https://github.com/alx-chuong/mcpstet/actions/runs/53125431131/job/164509887820) passed archive verification, launch, version and demo. WinGet 1.11.510 stopped at schema warnings during validation, before install. All three original manifests passed local `winget validate` with 1.30.320. The [Windows-only rerun](https://github.com/alx-chuong/mcpstet/actions/runs/53125741029/job/164510879008) at `8ba088e` pinned 1.30.320 and passed archive verification, package regeneration, validation and installation from local manifests. The linked executable matched the archive binary's hash and reported `mcpstet v0.2.0-rc.1`. Both demos passed |
| Update to a newer version with a protected server, then start the app | either | Manual check waived. The [scripted executable replacement](#automated-candidate-checks) covered the CLI only |
| Archive, with both checks from the README | Linux amd64 | [Passed](https://github.com/alx-chuong/mcpstet/actions/runs/53118027720/job/164486663729) checksum, attestation, version and demo |

## Order

1. Follow [Releasing](../../CONTRIBUTING.md#releasing). Check generated resources and CI, merge, dispatch `mac.yml` on the merged revision and wait for success.
2. Tag the verified merge commit `v0.2.0` to trigger publication. Verify stable checksums, attestations, version and clean installs for advertised methods.
3. Publishing a Homebrew tap or winget entry needs separate approval.

## Release notes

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
> **Results** ([evaluation report](https://github.com/alx-chuong/mcpstet/blob/v0.2.0/docs/EVALUATION.md))
> - The candidate matched the offline checks at `d3a2f7c`. The rerun omitted live models and the optional published-attack checks. Nothing was left out in 17,760 recorded changes, no tool was wrongly said to accept less, and the text from all 60 made-up attacks waited for review.
> - On the first screen, 63.84% of latest changes showed every item and text (target 70%) and 91.40% of latest local changes named every changed item (target 95%). The offline replay measured 94.53% of change summaries within the fixed-word budget (target 90%).
> - A person judged all 41 historical freezes to be false alarms. The candidate froze the same changes. In the ten-minute review, the maintainer found the next action clear in 5 of 6 summaries and agreed with 1 of 3 AI flags. Adaptive testing remains unmeasured.
>
> **Known limits**
> - Continuous guarding covers only local servers. Remote audits are one-time checks.
> - It compares what a server says about its tools, not what they do.
> - The maintainer waived real-use testing, manual checks and independent first use for v0.2.0. Full manual testing was not completed for Claude Code and Claude Desktop on Windows and macOS, or Cursor on Windows.
> - Homebrew and winget packages have not been published.
>
> Existing baselines work as before.
