#!/usr/bin/env python3
"""Standard-library simulator for the read-only South China Grid API subset."""
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import os

HOST = "0.0.0.0"
PORT = int(os.environ.get("CSG_SIM_PORT", "18095"))


class Handler(BaseHTTPRequestHandler):
    def do_POST(self):
        length = int(self.headers.get("Content-Length", "0"))
        body = self.rfile.read(min(length, 65536))
        if self.headers.get("x-auth-token") != "sim-authorized-session" or self.headers.get("custNumber") != "sim-customer-1":
            self.reply(401, {"sta": "04", "message": "authorized test session required"})
            return
        try:
            request = json.loads(body or b"{}")
        except json.JSONDecodeError:
            self.reply(400, {"sta": "02", "message": "invalid JSON"})
            return
        path = self.path.rstrip("/")
        if path.endswith("/eleCustNumber/queryBindEleUsers"):
            response = {"sta": "00", "data": [{"bindingId": "sim-account-001", "eleCustNumber": "SIM440100001", "areaCode": "440100", "eleAddress": "模拟用电户号"}]}
        elif path.endswith("/charge/queryUserAccountNumberSurplus"):
            if request.get("eleCustId") != "sim-account-001" or request.get("areaCode") != "440100":
                self.reply(400, {"sta": "02", "message": "unknown test account"})
                return
            response = {"sta": "00", "data": [{"balance": 18.75, "arrears": 0.0}]}
        elif path.endswith("/charge/queryDayElectricByMPointYesterday"):
            response = {"sta": "00", "data": {"power": 3.25}}
        else:
            self.reply(404, {"sta": "02", "message": "unsupported read-only endpoint"})
            return
        self.reply(200, response)

    def reply(self, status, value):
        raw = json.dumps(value, ensure_ascii=False).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json; charset=utf-8")
        self.send_header("Content-Length", str(len(raw)))
        self.end_headers()
        self.wfile.write(raw)

    def log_message(self, fmt, *args):
        print("CSG simulator: " + fmt % args, flush=True)


if __name__ == "__main__":
    server = ThreadingHTTPServer((HOST, PORT), Handler)
    print(f"South China Grid test simulator listening on {HOST}:{PORT}", flush=True)
    server.serve_forever()
