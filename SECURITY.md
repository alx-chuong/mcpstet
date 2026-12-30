# Security policy

## Reporting a problem

Please use GitHub's private vulnerability reporting: open the **Security** tab of
this repository and choose **Report a vulnerability**. Do not open a public issue
for anything that could be exploited.

Useful reports include an export or baseline file that shows the problem.

## What counts

MCPstet treats the exported tool list, and everything a guarded server sends, as hostile.
These are security bugs:

- `verify` exits 0 although a tool in the export changed.
- The review shows something other than what `approve` writes.
- Text in an export is hidden from the reviewer, or imitates MCPstet's own output.
- A website reads or answers a review that is open in your browser.
- Text of a server runs as code in the review page, or makes it load something.
- The summary of a review neither names nor counts a change, or the details do not show it.
- A change that MCPstet recognized as dangerous is approved without the server's name.
- A reply to `mcpstet_review` approves anything, the app receives the review link or its key,
  or a review opened from the app approves a `Needs you` decision, even with the right name.
- A review opened from the app turns something back on, takes a package update or approves
  a change the AI check let through. It may show and take back those AI decisions.
- An export or baseline makes MCPstet read or write outside `.mcpstet`.
- With `mcpstet guard`, a tool definition or instructions that nobody approved reach the
  client, or a call to a new or frozen tool reaches the server. For tools that a server shows
  only in results, this covers a changed or dangerous definition in a form the
  [design](docs/DESIGN-GUARD.md#tools-behind-other-tools-built) says is recognized.
- With the optional advisory AI check on, it approves a change, lowers a review level, or
  presents a server's text as MCPstet's own.
- `mcpstet guard` changes a part of the client's settings other than the entries of the
  servers you chose.
- An export that is within the size limits makes MCPstet hang or use excessive memory.

## What does not

- Approving from the summary with one click, without opening the details. That is intended,
  unless MCPstet recognized something as dangerous.
- `Approve all` in the list of `guard review`, which approves several servers without opening
  any of them. It is offered for eligible routine changes. Each frozen item has its own decision.
- A call to a tool with a routine update that waits for review. The app still sees the approved
  definition, and the server still receives the call.
- An incorrect opinion from the advisory AI check. The opinion is fallible and approval is manual.
- A server that behaves differently while its tool list stays the same.
- Someone who can already change both the baseline and the code-owner rules.
- A program that runs as you and changes the guard's approvals or the client's settings.
- A program or an AI agent that answers the prompt in a terminal it controls, or presses the
  button in a browser it controls. Both questions prevent accidents. Code-owner review is the
  control.
- A hook that answers yes to the question in Claude Code. That opens the page. An agent that
  controls your browser could then approve changes there. If you give it that access, leave
  `guard agent` off. A project's own server called `mcpstet` can also imitate the question and
  show a fake page. Run `mcpstet guard review` yourself if in doubt.
- Another person who is logged in to the same Linux computer, and takes the link to a review
  from the list of running programs before your browser uses it. A review opened from the app
  always uses the browser. To avoid this risk, decline and run `mcpstet guard review --terminal`.
- Tools that the exporter left out. See [docs/EXPORT.md](docs/EXPORT.md).
