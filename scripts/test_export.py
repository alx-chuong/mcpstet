"""Exercise the standalone launchers using only local, fabricated replies."""
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path
from tempfile import TemporaryDirectory
from threading import Thread
import os
import subprocess
import sys
import unittest


HERE = Path(__file__).resolve().parent
INIT = b'{"jsonrpc":"2.0","result":{"protocolVersion":"2025-11-25","x":{"id":2}},"id":1}'
TOOLS = b'{"jsonrpc":"2.0","id":2,"result":{"tools":[],"extra":9007199254740993}}'
NOTE = b'{"jsonrpc":"2.0","method":"notifications/test","params":{"id":2}}'
ERROR = b'{"jsonrpc":"2.0","id":2,"error":{"code":1,"message":"failed"}}'


class Server(BaseHTTPRequestHandler):
    def do_POST(self):
        request = self.rfile.read(int(self.headers["Content-Length"]))
        reply = INIT if b'"initialize"' in request else b""
        if b'"tools/list"' in request:
            reply = {"/empty": b"", "/wrong": INIT, "/error": ERROR}.get(self.path, TOOLS)
        if self.path == "/bad-init" and reply == INIT:
            reply = TOOLS.replace(b'"id":2', b'"id":1')
        if self.path == "/pages" and reply == TOOLS:
            reply = TOOLS.replace(b'"tools":[]', b'"tools":[],"nextCursor":"more"')
        self.send_response(200)
        if self.path == "/events" and reply:
            self.send_header("Content-Type", "text/event-stream")
            reply = b"data: " + NOTE + b"\n\ndata: " + reply + b"\n\n"
        else:
            self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(reply)

    def log_message(self, *_):
        pass


class Export(unittest.TestCase):
    def exercise(self, case, success, url=None):
        commands = []
        if os.name == "nt":
            for shell in ["powershell.exe", "pwsh.exe"]:
                commands.append([shell, "-NoProfile", "-File", "export.ps1", "-Out", "saved.json"] +
                                (["-Url", url] if url else ["-Command", f'python test_export.py {case}']))
        bash = r"C:\Program Files\Git\bin\bash.exe" if os.name == "nt" else "sh"
        commands.append([bash, "export.sh", "-o", "saved.json"] +
                        ([url] if url else ["--", "python", "test_export.py", case]))
        for command in commands:
            with self.subTest(launcher=command[0], case=case), TemporaryDirectory() as work:
                for name in ["export.sh", "export.ps1", "export_replies.py", "test_export.py"]:
                    (Path(work) / name).write_bytes((HERE / name).read_bytes())
                saved = Path(work) / "saved.json"
                saved.write_bytes(b"previous")
                p = subprocess.run(command, cwd=work, capture_output=True, timeout=20)
                self.assertEqual(p.returncode == 0, success, p.stderr)
                expected = INIT + b"\n" + TOOLS + b"\n" if success else b"previous"
                self.assertEqual(saved.read_bytes().replace(b"\r\n", b"\n"), expected)

    def test_command(self):
        for case in ["ok", "nested", "error"]:
            self.exercise(case, case == "ok")

    def test_http(self):
        with HTTPServer(("127.0.0.1", 0), Server) as server:
            Thread(target=server.serve_forever, daemon=True).start()
            try:
                for case in ["json", "events", "empty", "wrong", "error", "bad-init", "pages"]:
                    self.exercise(case, case in ("json", "events"),
                                  f"http://127.0.0.1:{server.server_port}/{case}")
            finally:
                server.shutdown()


if __name__ == "__main__":
    if len(sys.argv) == 1:
        unittest.main()
    else:
        for _ in range(3):
            sys.stdin.readline()
        sys.stdout.buffer.write(INIT + b"\n" + NOTE + b"\n")
        if sys.argv[1] != "nested":
            sys.stdout.buffer.write((ERROR if sys.argv[1] == "error" else TOOLS) + b"\n")
