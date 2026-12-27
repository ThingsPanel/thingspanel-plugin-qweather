#!/usr/bin/env python3
"""Small standard-library QWeather v1 current endpoint simulator for local acceptance."""
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import os

HOST = "0.0.0.0"
PORT = int(os.environ.get("QWEATHER_SIM_PORT", "8081"))

PAYLOAD = {
    "code": "200",
    "validTime": "2026-12-27T12:00+08:00",
    "temperature": {"value": 26.4},
    "feelsLike": {"value": 27.1},
    "humidity": {"value": 0.58},
    "cloudCover": {"value": 0.25},
    "pressure": {"value": 1008.2},
    "wind": {"speed": {"value": 3.4}, "direction": {"degree": {"value": 135}}}
}

class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        if not self.path.startswith("/weather/v1/current/"):
            self.send_error(404)
            return
        if self.headers.get("X-QW-Api-Key") != "simulator-key":
            self.send_error(401)
            return
        body = json.dumps(PAYLOAD, separators=(",", ":")).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json; charset=utf-8")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, fmt, *args):
        print("sim-qweather", fmt % args, flush=True)

if __name__ == "__main__":
    server = ThreadingHTTPServer((HOST, PORT), Handler)
    print(f"QWeather simulator listening on {HOST}:{PORT} (hostname: sim-qweather)", flush=True)
    server.serve_forever()
