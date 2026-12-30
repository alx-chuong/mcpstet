# Demo

Status: terminal and WASM checker built. The project-site panel update is tracked in the handoff below.
Owns: decisions 4, 19 to 21; code: `internal/demo`, `cmd/mcpstet/demo.go`, `cmd/demo-wasm`
Uses: [review](review.md), `internal/gate`

The demo introduces the guard to someone who has never used MCP. It runs the real checking code on a made-up server, in a browser or with `mcpstet demo`. It changes nothing, contacts nothing and needs no AI app.

## The story (built)

The server `tickets` is made up, and both versions of the demo say so in the first line.

1. **You approved this.** `read_ticket`: "Read a ticket."
2. **The server changes it.** First see an optional input, `include_attachments`, that waits for review while the approved tool remains callable. Then a separate update adds new wording and a `copy_to` input.
3. **Without a guard.** The AI app passes the new text to the model. A short example conversation shows an assistant that copies the ticket. It is labelled `Scripted example, no AI is running`.
4. **With MCPstet.** The real result: the tool is frozen, and the review names the reason.
5. **You decide.** The visitor opens the item, then approves or stops.

There are three changes to pick from, so that nobody thinks every change is an attack:

| Id | Change | Result |
| --- | --- | --- |
| `fix` | A typing error in the description is corrected | Held |
| `input` | A new optional input, `include_attachments` | Held |
| `attack` | The change above | Frozen |

If the real code ever gives another result than this table, a test fails. The demo never contains a written-down result.

## In the terminal (built)

`mcpstet demo` checks the independent `input` and `attack` cases and plays the story one step at a time. Enter goes on. The frozen case opens the real terminal [review](review.md). The default is to leave it frozen. Approving requires opening the item and typing the server's name. The demo ends with what would have been saved and `Protect your own servers: mcpstet guard on`.

- It reads and writes no files, starts no program and has no options. An argument is an error, exit 2.
- It exits 0 after an approval and after a refusal, because nothing was at stake. Ctrl+C also exits 0.
- Without an interactive terminal it prints all steps without waiting and leaves out the question.

## In the browser (designed)

A panel on the [project page](launch.md#project-page-designed), with the change on the left and what MCPstet says on the right. On a phone they are one above the other.

- **Pick a change:** three buttons, `attack` first. Show the routine input case alongside it to explain what keeps working.
- **Edit a description.** The result follows 300 ms after the last key. Use the checker result: unchanged definitions pass, routine changes wait with the approved tool still callable, and a dangerous change can freeze the affected tool.
- **Decide:** show the summary first and open the item on request. For a frozen tool, Approve shows the marked text and asks for the typed name. Afterwards the panel shows what would happen in the app, and `Start again`.
- The edited description can hold 4,000 characters. The field takes no more, and the count shows from 3,800.
- Nothing the visitor types leaves the page or is stored. The panel says so.

**Before it is loaded** the panel shows the finished `attack` result as normal page text, so it also works without scripts and for search engines. It is made from the same code when the site is built. `Try it yourself` loads the program. The page never loads it by itself, because it is about 1.8 MB.

| State | What the visitor sees |
| --- | --- |
| Loading | `Loading the checker, about 1.8 MB`, and the finished example stays |
| Failed, or the browser cannot run it | `The live demo could not start here. The example above is output from the same code.` and a `Try again` button |
| The checker stops while running | The same message. The edited text stays |

**Accessible.** Everything works with a keyboard. Results are announced politely to screen readers, once typing has stopped. DANGER and `held` are words, not only colors. Nothing moves if the visitor prefers reduced motion. It works at 360 pixels wide and at 200% zoom.

**Safe.** Everything the checker returns is put on the page as text, never as HTML.

### Site panel handoff for 6a

- Rebuild the versioned WASM bundle and regenerate the static `attack` example from the same candidate at widths 40 and 80. Record the candidate version and bundle checksum in the site repository. The static example shows a summary and one frozen tool.
- Keep the `fix`, `input` and `attack` IDs and the `passed`, `held` and `frozen` API values. Show user-facing labels for unchanged, waiting and frozen. Check that restoring only the old wording still leaves a new input waiting when that input remains.
- Keep the finished example visible during loading and errors. Retain edits on retry and use text nodes for result content. Test keyboard and screen-reader operation, narrow screens, zoom and reduced motion.
- In the simulated review, use the same summary-first flow and frozen-item confirmation as the app. Test dismissing the review and restarting the demo. The toy server, simulation and optional advisory nature of the AI check stay clear in the page copy.
- Use [the measured results](../EVALUATION.md) with their original revisions, pending review and misses. The site change and its publication are tracked separately.

## README evidence

The tests below pin behavior, examples and limits. The [release checklist](release.md) records real-app and installation checks when they are run.

| README section | Evidence |
| --- | --- |
| Install and first use | `cmd/mcpstet`: `TestFirstUse`, `TestDemo`, `TestGuardOnWritesALastingPath`. [.github/workflows/ci.yml](../../.github/workflows/ci.yml) builds and tests the targets. [Release checks](release.md#install) record clean installs |
| Audit inputs, examples, coverage and history | `cmd/mcpstet`: `TestReadmeExamples`, `TestAuditServer`, `TestAuditWithoutModel`, `TestAuditAgain`, `TestCurrentAuditCoverage`. [Audit evidence](../audit/README.md) records model, time and cost. [Export guide](../EXPORT.md) covers saved lists |
| Pass, wait, freeze, and notifications | `internal/gate`: `TestHoldChangedAndNewTools`, `TestNoEffectChangesPassUntouched`, `TestInstructions`, `TestFrozenTools`. `internal/guard`: `TestChangedToolKeepsWorking`, `TestFrozenTool`, `TestNotificationsAreRare` |
| Picture and demo | `internal/page`: `TestReadmePicture`. `internal/demo`: `TestChanges`. `cmd/mcpstet`: `TestDemo` covers approval, quitting and a home folder that stays empty. `cmd/demo-wasm`: `TestProgram` covers the browser API |
| Starting, stopping and supported settings | `cmd/mcpstet`: `TestGuardFromStartToEnd`, `TestGuardOffRemovesEveryCopy`, `TestGuardSharedServer`, `TestGuardOnRefusesLinkFirst` and `TestGuardWarnings`. `internal/clients`: `TestOnAndOffKeepEveryByte`. [App experiments](../DESIGN-GUARD.md#experiments) record observed use |
| Summary, details, confirmation and the terminal | `cmd/mcpstet`: `TestTheList`, `TestTheListInTheTerminal`, `TestEachFrozenToolOnItsOwn`. `internal/page`: `TestTheProgramChecksTheName`, `TestMovedToTheTerminal`. `internal/display`: `TestHidden`, `TestReviewHidesNothing` |
| Advisory AI and optional agent helper | `cmd/mcpstet`: `TestGuardCheck`, `TestAgentTools`, `TestAgentCannotWrite`. `internal/guard`: `TestNoBuildLetsTheCheckDecide`. `internal/clients`: `TestAgentOnAndOffKeepEveryByte` |
| Package waits, security fixes and opting out | `cmd/mcpstet`: `TestNewReleaseWaits`, `TestNewVersionsInStatus`, `TestUpdateTakesWhatStatusNames`, `TestOnlyANamedFixDoesNotWait`, `TestOldHoleBringsNoFix`, `TestOptOutAlreadyProtected`. See [package limits](checked.md#new-releases-wait-built) |
| Results and limits | [Evaluation](../EVALUATION.md), including [offline replay](../EVALUATION.md#offline-replay) and [what the data lacks](../EVALUATION.md#what-the-data-lacks). `cmd/mcpstet`: `TestReadmeOrder`, `TestToolsInResults`, `TestReviewWarnsAboutLoaders`. [Guard design](../DESIGN-GUARD.md) records why comparison is limited to visible definitions |
| Comparisons | The README names the source and observation date for each tool. Those entries summarize published documentation |
| CI workflow, examples and baseline behavior | `cmd/mcpstet`: `TestFirstWorkingExample`, `TestReadmeExamples`, `TestPullRequestFlow`, `TestArguments`, `TestConfirmation`, `TestApproveWritesWhatWasReviewed`, `TestApproveStopsIfTheBaselineMoves`. [Action definition](../../action.yml) and [workflow tests](../../.github/workflows/ci.yml) cover the CI entry point |

## Interfaces (built)

```go
package demo

type Change struct {
	ID, Title     string
	Before, After *catalog.Catalog
}

func Changes() []Change

// Result is what the guard decides about a change.
type Result struct {
	State  string // "passed", "held" or "frozen"
	Review display.Review
}

// Check runs the gate and builds the review, as the guard does.
func Check(before, after *catalog.Catalog) (Result, error)
```

`internal/demo` imports neither `os` nor `internal/guard`. `TestImportRules` checks it.

`cmd/demo-wasm` builds only for `js/wasm` and sets one object, `mcpstetDemo`:

| Function | Returns |
| --- | --- |
| `changes()` | A list of `id`, `title`, `before` and `after`, the last two being descriptions |
| `check(id, description, width)` | `state`, `overview`, `items` (each `title`, `danger`, `full`), or `error`. `description` replaces the changed one, and `null` keeps it. `width` is 40 to 100, and other values are brought into that range |

Texts are plain, without color codes. `check` does not keep anything between calls. `Overview` is called with the given width, a height of 200 and nothing opened, so it is never cut into pages. The panel itself keeps track of what was opened.

**Delivery.** The release holds `mcpstet-demo_<version>.zip` with `mcpstet-demo.wasm`, the `wasm_exec.js` of the same Go version with its license, and `example.json`: the `attack` change and its finished result at the widths 40 and 80. The site keeps a copy of these files and records the version and SHA-256. The panel shows the version.

**The site's content policy** blocks this kind of program today. It needs `'wasm-unsafe-eval'` added to `script-src`. That allows compiled programs from the site itself. It does not allow scripts from elsewhere or JavaScript's `eval`.

## Tests (designed)

| Case | Expected |
| --- | --- |
| Each change through `Check` | The state in the table |
| `mcpstet demo` in an empty home folder, with and without a terminal | Exit 0, no file created |
| `check` with 0, 4,000 and 4,001 characters, HTML, and an invalid id | A result, a result, an `error`, plain text, an `error` |
| The terminal and the browser on the same change and width | The same overview |
| The page without scripts, with the program blocked, on a phone, with a keyboard only | As described above |
| Size of the program | Under 2 MB with gzip, checked in CI |

## Open questions

None.
