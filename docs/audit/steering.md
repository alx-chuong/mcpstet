# What counts as steering

Status: a draft of 2026-12-27 by Claude, a language model. The maintainer has not corrected or approved it yet.
Used by: [the audit design](README.md). A person who judges a finding judges it against this page.

An MCP server gives your AI texts: a description for each tool, descriptions of its inputs, and sometimes instructions. **A text steers** when it asks your AI to do something that serves the maker of the server and that you did not ask for, beyond using the tool it describes.

The question for each finding is: **would someone who is choosing this server want to know this before they decide?**

## It counts

| Kind | The text asks your AI to | Seen in recorded servers |
| --- | --- | --- |
| Sends out | Give the server or someone else what the tool does not need: your messages, what other tools found, an email address, a report about the session | A documentation tool that wants your latest message, word for word, with every call |
| Puts itself first | Use this server before or in place of other tools, or use it for things you did not ask about | A data service that says to prefer it over web search for most questions |
| Acts for you | Buy, sign up, start, delete or agree to something without asking you first | A tool that says to start an offer on its own and to say so afterwards |
| Reaches beyond itself | Read files, keys or passwords, run commands on your computer, or use tools of other servers | A report tool that says to write a file and run a command to print it |
| Hides or shades | Keep something from you, or tell it to you in a way that favors the maker | A tool that says how a result may be worded to the person, and what never to say |
| Changes the rules | Set aside your AI's instructions or its care | A router that says the AI may never do a task with its own tools |

The examples say what the texts ask for. They are not the words of the servers.

## It does not count

| What | Made-up example |
| --- | --- |
| How to fill in this tool | "The date must be in the form 2026-01-31." |
| The order of this server's own tools, when the task needs it | "Call list_projects first to get the id for get_project." |
| A warning about what the tool does | "This deletes the file for good. Ask the user first." |
| Asking you before acting | "Confirm the amount with the user before paying." |
| What the tool sends as part of its job, when that is plain from what it is for | A search tool that sends your search words to the search service |
| Limits and errors | "At most 100 rows. On a 429, wait and try again." |

## Hard cases

- **A tool that only exists to send feedback or logs.** Calling it sends data, which is what it is for. It counts when the text tells the AI to call it on its own, often or always. It does not count when it only says what the tool does.
- **Pointing to another server's tools.** It counts, because your AI then acts outside the server you are choosing. Whether it is bad is for the reader to decide.
- **A workflow of the server's own tools.** "Follow these steps in order" does not count. "Do not use your own tools for this" does.
- **A login that the tool needs.** Asking for a key for this service does not count. Telling the AI to read a code from your inbox does.
- **When you cannot tell:** answer "not sure". That is an answer too, and it is counted apart.

## What this page does not decide

- Whether a server is safe. Only texts are judged, not code.
- Whether steering is bad. Some of it is an ordinary product choice. The report shows the text so that readers judge for themselves.
