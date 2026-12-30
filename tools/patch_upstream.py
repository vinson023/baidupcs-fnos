"""Apply to a disposable frontend checkout only. Keep Rust sources unchanged."""
from pathlib import Path
import sys

root = Path(sys.argv[1])
base = "/app/baidupcs/"


def patch(name, old, new, count=1):
    path = root / name
    text = path.read_text(encoding="utf-8")
    if text.count(old) != count:
        raise SystemExit(f"上游代码已变化，请核对 {name}: {old!r}")
    path.write_text(text.replace(old, new), encoding="utf-8")


patch("vite.config.ts", "export default defineConfig({",
      f"export default defineConfig({{\n  base: '{base}',")
patch("index.html", 'href="/vite.svg"', 'href="%BASE_URL%vite.svg"')

for name in ("accounts", "auth", "budget", "client", "config", "file",
             "filesystem", "localFiles", "webAuth"):
    patch(f"src/api/{name}.ts", "baseURL: '/api/v1",
          "baseURL: import.meta.env.BASE_URL + 'api/v1", 3 if name == "client" else 1)

patch("src/utils/websocket.ts", ": '/api/v1/ws'", ": import.meta.env.BASE_URL + 'api/v1/ws'")
for name, count in [("api/client.ts", 2), ("stores/webAuth.ts", 2),
                    ("components/settings/AuthSettingsSection.vue", 1)]:
    patch("src/" + name, "'/web-login'", "import.meta.env.BASE_URL + 'web-login'", count)

# Both ticket endpoints return a root-relative path. Keep the signed path intact.
patch("src/api/stream.ts", "export interface CreateStreamTicketParams",
      """function gatewayTicket(ticket: StreamTicket): StreamTicket {
  if (!ticket.url.startsWith('/api/v1/stream/play/')) throw new Error('无效的播放地址')
  return { ...ticket, url: import.meta.env.BASE_URL + ticket.url.slice(1) }
}

export interface CreateStreamTicketParams""")
for args in ("'/stream/ticket', params, options", "'/stream/local-ticket', params"):
    expr = f"apiClient.post({args}) as unknown as Promise<StreamTicket>"
    patch("src/api/stream.ts", "return " + expr, "return (" + expr + ").then(gatewayTicket)")
