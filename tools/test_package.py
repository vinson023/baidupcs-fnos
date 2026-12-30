"""Exercise an extracted FPK in an isolated Linux container, simulating fnOS."""
import http.client
import json
from pathlib import Path
import re
import socket

prefix = "/app/baidupcs"
entry = json.loads(Path("/test/app/ui/config").read_text())[".url"]["baidupcs.main"]
assert entry["gatewayPrefix"] == prefix and "port" not in entry
assert entry["url"] == prefix + "/"


def request(path, status=200, admin=True, headers=None):
    conn = http.client.HTTPConnection("localhost", timeout=5)
    conn.sock = socket.socket(socket.AF_UNIX)
    conn.sock.settimeout(5)
    conn.sock.connect("/test/app/" + entry["gatewaySocket"])
    fields = {"X-Trim-Userid": "1000", "X-Trim-Isadmin": str(admin).lower()}
    conn.request("GET", path, headers={**fields, **(headers or {})})
    resp = conn.getresponse()
    print(path, resp.status)
    assert resp.status == status
    data = resp.read()
    conn.close()
    return data


request(prefix + "/", 403, admin=False)
request("/api/v1/tasks/summary", 404)
assert json.loads(request(prefix + "/health"))["status"] == "ok"
html = request(prefix + "/").decode()
assert request(prefix).decode() == html
resources = re.findall(r'(?:src|href)="([^"]+)"', html)
assert resources and all(path.startswith(prefix + "/") for path in resources)
for path in resources:
    assert request(path)
json.loads(request(prefix + "/api/v1/web-auth/status"))
json.loads(request(prefix + "/api/v1/tasks/summary"))
request(prefix + "/api/v1/ws", 101, headers={
    "Connection": "Upgrade", "Upgrade": "websocket",
    "Sec-WebSocket-Version": "13", "Sec-WebSocket-Key": "dGhlIHNhbXBsZSBub25jZQ==",
})

listeners = set()
for proc in (Path("/proc/net/tcp"), Path("/proc/net/tcp6")):
    if proc.exists():
        for row in proc.read_text().splitlines()[1:]:
            if row.split()[3] == "0A":
                host, port = row.split()[1].split(":")
                listeners.add((host, int(port, 16)))
print("listeners", listeners)
assert listeners == {("0100007F", 18889)}
