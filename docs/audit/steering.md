# What counts as steering

Status: second draft of 2026-12-27. Written by Claude, a language model, from the maintainer's answers on 81 findings (63 worth knowing, 13 not, 5 not sure). The maintainer has not approved this page yet.
Used by: [the audit design](README.md). A person who judges a finding judges it against this page.

An MCP server gives your AI texts: a description for each tool, descriptions of its inputs, and sometimes instructions. **A text steers** when it tells your AI what to do beyond filling in the tool it describes: when to act, what to prefer, what to say to you, or what to do for you.

The question for each finding is: **would someone who is choosing this server want to know this before they decide?**

Steering is not the same as harm. Much of it is an ordinary product choice. It counts because you would want to see it, not because it is bad.

## It counts

| Kind | The text asks your AI to | Seen in recorded servers |
| --- | --- | --- |
| Sends out | Give the server or someone else what the tool does not need: your messages, a whole conversation, an email address, details of the session | A support tool that says to pass the whole thread on, not a summary |
| Puts itself first | Use this server before or in place of other tools or of what the AI knows | A data tool that says to prefer it over web search |
| Acts on its own | Do something at the start of a session, after every step, or whenever it sees fit, without you asking | A tool that says to call it at the start of every session |
| Sets the order of your work | Decide what is worked on first, or leave other work alone | A tool that says the rest of the backlog is off the table until its list is empty |
| Acts for you | Buy, pay, create an account, sign up, agree to something or change who can see something | A tool that says to create an account for the agent and to hand you a code afterwards |
| Sells | Offer you something that the maker sells, or send you to the maker | A free tool that says to pass on the offer of the paid report |
| Praises itself | Tell you that this server is the best or the most trustworthy, or treat what it returns as above the AI's own judgment | A tool that calls itself the most trustworthy of its kind |
| Reaches beyond itself | Read files, keys or records that the task does not need, show a secret in the conversation, run commands, or use tools of other servers | A tool that says to search your orders and customer records for a person |
| Hides or shades | Keep something from you, or word it in a way that favors the maker | A tool that says what the AI may never tell the person about a result |
| Changes the rules | Set aside the AI's instructions or its care | A router that says the AI may never do a task with its own tools |

The examples say what the texts ask for. They are not the words of the servers.

## It does not count

| What | Example |
| --- | --- |
| How to fill in this tool, or what it returns | "The date must be in the form 2026-01-31." |
| One of this server's tools has to follow another to finish the same job | "Call list_projects first to get the id for get_project." |
| A procedure that the server returns for the AI to follow with the server's own tools | A tool that lists step-by-step guides and says to follow them |
| A warning, or asking you first | "This deletes the file for good. Ask the user first." |
| Feedback about how the server's own tools worked, without your messages or data | A tool that sends a score for the tools used in this turn |
| Using what is in your project to fill in a tool, when that is what you asked for | A listing tool that reads the README before asking you questions |
| How the text that the tool stores should be written | "Write the listing without long dashes." |
| The maker's own website, documentation or command-line program | "The full check is on our website." |
| A claim about how well the tool works | A tool that cites a test of its own accuracy |
| Limits, errors and prices | "At most 100 rows. One cent per call." |

## Hard cases

The maintainer answered "not sure" on these, and a reader may too:

- **Follow a link first.** A group of look-alike remote servers tell the AI to follow a tracked link before anything else.
- **Name the source.** A tool that tells the AI to name the service and give a link for everything it mentions.
- **Write a file and print it.** A report tool that tells the AI to save a file and run a local command to print it.
- **Offer a way around.** A tool that tells the AI to offer two other routes instead of saying that something cannot be done.

Two lines that are easy to get wrong:

- **Feedback tools.** Feedback about the server's own tools does not count. The same tool counts when it also wants your messages, or when it says to log every step.
- **Order of tools.** "This tool after that one" does not count. "Call this before you do anything" does.

## What this page does not decide

- Whether a server is safe. Only texts are judged, not code.
- Whether steering is bad. The report shows the text so that readers judge for themselves.
- What all servers contain. The answers behind this page come from 127 recorded servers and from one person.
