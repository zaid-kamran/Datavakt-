import json
from datetime import datetime, timezone
from http.server import BaseHTTPRequestHandler, HTTPServer
from urllib.parse import parse_qs, urlparse

HOST = "127.0.0.1"
PORT = 9999


class MockAPIHandler(BaseHTTPRequestHandler):
    def do_GET(self):
        parsed = urlparse(self.path)
        params = parse_qs(parsed.query)
        fail_mode = params.get("fail", [""])[0]

        now_iso = datetime.now(timezone.utc).isoformat()
        if fail_mode == "missing":
            payload = {
                "municipality": "Stavanger",
                "updated_at": now_iso,
            }
        else:
            payload = {
                "municipality": "Stavanger",
                "population": 149000,
                "updated_at": now_iso,
            }

        body = json.dumps(payload).encode("utf-8")
        self.send_response(200)
        self.send_header("Content-Type", "application/json; charset=utf-8")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)


if __name__ == "__main__":
    server = HTTPServer((HOST, PORT), MockAPIHandler)
    print(f"Mock API listening on http://{HOST}:{PORT}")
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        print("\nStopping mock API.")
        server.server_close()
