"""Select complete MCP replies without serializing the server's numbers again."""
import json
import sys
from pathlib import Path


def unique(pairs):
    result = dict(pairs)
    if len(result) != len(pairs):
        raise ValueError("duplicate JSON member")
    return result


def invalid(value):
    raise ValueError("invalid JSON number")


def response(raw):
    obj = json.loads(raw.decode("utf-8"), object_pairs_hook=unique,
                     parse_constant=invalid)
    if not isinstance(obj, dict):
        raise ValueError("expected a JSON-RPC object")
    if "method" in obj and "result" not in obj and "error" not in obj:
        return None
    key = obj.get("id")
    result = obj.get("result")
    if (obj.get("jsonrpc") != "2.0" or type(key) is not int or key not in (1, 2)
            or "method" in obj or "error" in obj or not isinstance(result, dict)):
        raise ValueError("expected a successful JSON-RPC reply")
    if key == 1 and (not isinstance(result.get("protocolVersion"), str) or "tools" in result):
        raise ValueError("expected an initialize reply")
    if key == 2 and (not isinstance(result.get("tools"), list)
                     or "protocolVersion" in result or result.get("nextCursor") is not None):
        raise ValueError("expected a complete tool list in one response")
    return key


def messages(body):
    if body.lstrip().startswith(b"{"):
        yield body
        return
    # An SSE event ends with a blank line. Join only its data fields.
    data = []
    for line in body.replace(b"\r\n", b"\n").replace(b"\r", b"\n").split(b"\n")[:-1]:
        if line.startswith(b"data:"):
            data.append(line[5:].removeprefix(b" "))
        elif not line and data:
            if any(data):
                yield b"\n".join(data)
            data.clear()
    if data:
        raise ValueError("truncated event stream")


def main(mode, source, target):
    raw = Path(source).read_bytes()
    if mode == "stdio":
        # The server can still be writing its last line.
        records = raw.split(b"\n")[:-1]
        expected = {1, 2}
    else:
        records = messages(raw)
        expected = {int(mode)}
    replies = {}
    for line in records:
        if not line.strip():
            continue
        key = response(line)
        if key is None:
            continue
        if key not in expected or key in replies:
            raise ValueError("unexpected or repeated reply id")
        replies[key] = line
    if replies.keys() != expected:
        return 1
    Path(target).write_bytes(b"".join(replies[k] + b"\n" for k in sorted(expected)))
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main(*sys.argv[1:]))
    except (ValueError, OSError, RecursionError) as error:
        print(f"Invalid export ({error})", file=sys.stderr)
        sys.exit(2)
