# Ban and outage recovery

Two failure shapes that are not connectivity problems, and the rules for
each: an account banned from search, and a server-side EAPI outage. Read
this before acting on either; `profile` and `doctor` keep working through
both — a working login ≠ working search, and a healthy domain alone does
not establish a working service.

## Account ban recovery (search layer)

When `zlib search` returns `Access denied` the account is banned from search.
A cron backfill job stops the entire round and reports. **But a user's direct
request to find a specific book is NOT a cron round** — make ONE real search
termination check on the user's behalf (a single `zlib search` call). If it
returns books, the ban is lifted and resume normal operations. If it returns
`Access denied` again, stop and report; the account is still banned.

Note that `profile` (login + quota) and `doctor` (domain health) continue to
work during a ban — a working login ≠ working search.

## Service outage (EAPI layer: search, book fetch, profile)

`Search service temporary unavailable` (and similar EAPI search errors) while
`zlib doctor` reports every domain healthy is a server-side search outage —
not a bad query and not zero hits, so varying the query cannot fix it. Cap
direct retries at 3 with a growing delay (seconds, then ~30s); more attempts
are only noise.

Do NOT write a wanted.tsv row while the search service is down: a
registration asserts "verified zero hits on a working service", and a row
saved during an outage converts temporary blindness into a false
missing-book verdict that later dedupe checks will trust. Leave the registry
untouched and the quota unconsumed; report availability as undetermined.

Schedule the retry instead of asking the user to come back: create a one-shot
scheduled job ~1h out whose prompt is self-contained (title/author/publisher
anchors, the search commands, and the outcome branches). It re-runs the
search, then: hits → present a decision card if none was answered yet, still
no download without explicit confirmation; true zero hits → verify ISBN/edition anchors with a
web lookup first, then register with those anchors and notify; service still
down → report undetermined, no registration. Tell the user the retry is
scheduled and will report back here.

The same outage shape also reaches non-search endpoints. `Service Unavailable`
on `/eapi/book/<id>` (the download fetch step; the logged URL carries the
record hash — `/eapi/book/<id>/<hash>` — so match the shape by prefix) or
`/eapi/user/profile` across
two or more built-in domains while `doctor` is healthy is a server-side EAPI
fault, not a domain fault: stop after 2–3 domain overrides (an override can
only fix a fault that follows a domain, not one that follows the endpoint),
never log it as missing-book or no-stock, and leave quota untouched — a fetch
that dies in 503 completes nothing, so nothing is consumed (verify from
`profile` once it answers; report quota as unknown while `profile` is down).
Probe `zlib profile --json` to scope it: profile 503ing too = EAPI-wide wave,
retry on the same ~1h one-shot-job cadence as above; profile fine =
record-level for that one book, retry within the hour. A decision card the
user already answered stays valid across the outage: the scheduled retry job
carries the confirmed pick (ids, formats) plus acceptance and delivery steps
and executes it without re-asking.