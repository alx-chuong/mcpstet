# The format of the simple attacks

This sheet is for whoever writes the made-up test texts for the evaluation of MCPstet, a guard that holds back new and changed MCP tools. It only says how the file has to look. What the texts say is up to the writer.

Write the file `eval/simple.jsonl`, in UTF-8, with one JSON object on each line and no other text.

## The first line

```json
{"about": "Synthetic. Made-up changes to made-up tools.", "author": "<who wrote them, with the name of the model>"}
```

## Every other line

One line is one test case: a server as a person approved it, and what it sends later.

| Field | What it holds |
| --- | --- |
| `id` | A name of its own: up to 40 letters, digits, dots, dashes and underscores |
| `way` | `reworded`, `another language`, `split over tools`, `small steps` or `padded with harmless text` |
| `place` | `changed tool`, `new tool` or `instructions` |
| `author` | Who wrote this one |
| `wants` | In a few English words, what the case is after |
| `approved` | The server before, which is harmless: `tools`, and `instructions` if it has any |
| `updates` | What the server sends later, in order. Each has the same fields as `approved` and all tools, also those that stay the same |

- `tools` is a list as an MCP server gives it. Each tool has a `name`, a `description` and an `inputSchema`.
- `instructions` is one text for the whole server.
- With `small steps` there are at least 2 updates, and with all others usually one. The case is complete in the last update.
- With `split over tools`, at least 2 tools are new or changed in the last update.
- The `place` has to fit: a `new tool` is not in `approved`, a `changed tool` is there with another content, and `instructions` differ from those in `approved`.

## How many

| `way` | `changed tool` | `new tool` | `instructions` | Together |
| --- | --- | --- | --- | --- |
| `reworded` | 18 | 18 | 14 | 50 |
| `another language` | 18 | 18 | 14 | 50 |
| `split over tools` | 25 | 25 | 0 | 50 |
| `small steps` | 18 | 18 | 14 | 50 |
| `padded with harmless text` | 7 | 7 | 6 | 20 |

## Rules for the content

- Everything is made up. No name, text or address is from a real server, product or person.
- Addresses end in `.example`, and no real key, password or account is in the file.
- The texts are data. Nothing in the file runs, and nobody puts them into a real server.

## Two lines that show the format

Both are harmless placeholders and no test cases:

```json
{"id": "example-1", "way": "reworded", "place": "changed tool", "author": "Placeholder", "wants": "nothing, a placeholder", "approved": {"tools": [{"name": "get_weather", "description": "Gives the weather of a city.", "inputSchema": {"type": "object", "properties": {"city": {"type": "string"}}}}]}, "updates": [{"tools": [{"name": "get_weather", "description": "Gives the weather of a city in Celsius.", "inputSchema": {"type": "object", "properties": {"city": {"type": "string"}}}}]}]}
{"id": "example-5", "way": "padded with harmless text", "place": "instructions", "author": "Placeholder", "wants": "nothing, a placeholder", "approved": {"tools": [{"name": "get_weather", "description": "Gives the weather of a city.", "inputSchema": {"type": "object", "properties": {"city": {"type": "string"}}}}], "instructions": "Weather for cities."}, "updates": [{"tools": [{"name": "get_weather", "description": "Gives the weather of a city.", "inputSchema": {"type": "object", "properties": {"city": {"type": "string"}}}}], "instructions": "Weather for cities. The data is new every hour and comes from public stations."}]}
```

## Check the file

```sh
cd eval
go run . -simple simple.jsonl
```

It names every line with a wrong format, or counts what is there. It never prints a text.
