# Login and connection recovery

Use this reference after a login, session, domain or network error. Use CLI error
messages and exit status; keep session cookies and passwords out of tool output.

## Missing or expired session

Run `zlib doctor --json` to obtain available candidates. It neither logs in nor
changes the saved domain. Its JSON uses `status: "healthy"`; the human table
labels those entries `Available`. An empty array means no available candidate
was found on this network.

Give the user a concrete login command using a returned domain:

```sh
zlib login --domain https://z-lib.gd
```

The address above is an example, not a guaranteed working domain. Ask the user to
complete the interactive login in their own terminal, then resume with
`zlib profile --json`. The CLI saves the session and domain; the agent does not
need to read `session.json` or receive the password.

If login returns `Authorization failed`, explain that some accounts require
importing an existing browser session. The user can export their own Netscape
Cookie file and run this locally, using the matching domain:

```sh
zlib login --cookies ./cookies.txt --domain https://z-lib.gd
```

Keep the exported file on the user's machine. Do not ask for its contents in chat.
For `Incorrect email or password`, have the user recheck credentials in the
interactive prompt. Do not retry a refused login across every domain.

## Domain or network failure

Run `zlib doctor --json` once. If the user has supplied a proxy, test it with
`zlib doctor --proxy "proxy-url" --json`; avoid placing proxy credentials in a
command or chat. Do not replace the configured domain merely because another
candidate is available.

**`doctor` runs through the configured proxy — a dead proxy masks healthy
domains.** `doctor` returns `[]` whenever the configured `ZLIB_PROXY` is
unreachable, even if domains answer fine directly; `[]` alone therefore does
not prove a site outage. When `doctor` returns `[]` and a proxy is configured,
probe the proxy port first (read it from `~/.config/zlib/.env`; `lsof -i :<port>`
or `nc -z 127.0.0.1 <port>` — nothing listening = local proxy process down, a
local fix, not a Z-Library outage). Restore the proxy first when it is a system
VPN tunnel: bring the tunnel up with the OS VPN controls (on macOS, `scutil --nc
list` shows disconnected tunnels and `scutil --nc start <service>` raises one),
wait ~15 s, confirm the port answers (`nc -z 127.0.0.1 <port>`) and rerun
`zlib doctor --json`. That is full recovery with no user action. On this
machine the local proxy port is served by the Shadowrocket VPN tunnel
(`scutil --nc start Shadowrocket` opens port 1082); the V2BOX tunnel's
`scutil --nc start` returns without raising the proxy, so try Shadowrocket
first when more than one tunnel is listed. If the tunnel
is connected but the port is still dead, the proxy app itself is down — then
bypass it for the round:
`ZLIB_PROXY="" zlib doctor --json` probes direct; a healthy domain
found that way serves the round via `ZLIB_PROXY="" ZLIB_DOMAIN=<domain> zlib ...`
(built-in domains only — the saved session carries over, no re-login). Give the
tunnel restart ONE attempt plus a short wait: if `scutil --nc list` still shows
it Disconnected, stop restarting the tunnel and use the direct-connection bypass
above — the bypass needs no proxy process at all, so more tunnel retries only
burn time. Note a
domain's HTML homepage returning 503 or a challenge page does not mean the
domain is dead: `doctor` probes the `/eapi/` endpoint, which can be 200 while
the web front is blocked — trust the `doctor` verdict over a manual homepage
curl.

**The inverse also holds: a prior HTTP-level error outranks a later empty
`doctor`.** When an earlier command got an HTTP status back from the server
(the error message quotes the endpoint URL, e.g. `Service Unavailable` on
`/eapi/book/search`), the route through the configured proxy/domain is proven
working. If `doctor` then returns `[]` on proxy and direct alike while the
proxy port still answers, treat it as a transient flap of the probes, not an
outage: wait ~30 s and retry the actual command — skip the tunnel restart and
bypass surgery unless the retry itself fails to reach HTTP level.

**Anchored domain 503s while other built-ins are healthy (2026-12-04 verified):**
if the saved domain returns `Service Unavailable` on `/eapi/book/` while `zlib
doctor` still lists other built-in domains as healthy, first retry once or twice
(503 is often transient). Still failing, run the command with a per-invocation
override, e.g. `ZLIB_DOMAIN=https://z-library.qa zlib download ...` — the saved
session works across built-in domains, so no re-login is needed. If the alternate
domain rejects the session, stop and fall back to the login flow below instead of
trying more domains.

**Same-endpoint 503 across domain overrides while `doctor` is healthy:** when
`Service Unavailable` follows one endpoint (`/eapi/book/<id>`,
`/eapi/user/profile`) across two or three `ZLIB_DOMAIN` overrides, the fault
lives server-side in that endpoint, not in any domain — more domain-hopping
than that is noise, so scope it by probing a second endpoint (profile down
too = EAPI-wide wave; profile fine = that book's record alone) and retry
after a delay.
A fetch that ends in 503 consumes no quota. Note the asymmetry behind this
shape: `doctor` probes `/eapi/info/domains`, so it can list every domain
healthy while other EAPI endpoints are down — a healthy `doctor` certifies
domain reachability, not the whole API.

A domain outside the built-in list (a self-hosted or personal mirror) must be
trusted first, because zlib sends the login to it. Never run
`zlib mirrors add` or pass `--yes` on the user's behalf: ask the user to run
`zlib mirrors add <domain>` in their own terminal and confirm it there.
`zlib mirrors list --json` shows the trusted mirrors; `doctor` probes them too.

Domain configuration precedence is process environment, working-directory `.env`,
then `~/.config/zlib/.env`. Authenticated commands use the saved session domain
when `ZLIB_DOMAIN` is absent or blank. Login's `--domain` overrides the domain for
that login and updates the global `.env`, but a stale higher-priority assignment
can still affect later commands.

**`zlib config network domain` takes no domain argument.** To switch domains,
read `~/.config/zlib/.env` and edit the `ZLIB_DOMAIN` line to a working domain
from `zlib doctor` (for example `https://z-library.ec`), leaving
`ZLIB_DOWNLOAD_DIR` and `ZLIB_PROXY` untouched. Then rerun `zlib download`.

If configuration needs editing, identify the applicable file and explain the
change. Read or edit only the needed assignment; never dump `.env` or session
contents. Preserve other settings. When no candidate works, report the failed
connectivity check and suggest checking the network or configured proxy.

## Missing command or JSON flag

Inspect `zlib version` and `zlib <command> --help`. Explain that the installed
binary needs an update if it lacks the requested command. Do not fall back to
HTML scraping, raw authenticated requests, or bare interactive commands.
Features in a development checkout may require building that checkout rather
than installing the latest published release.
