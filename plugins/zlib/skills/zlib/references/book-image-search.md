# Book-image search flow

The full "a book image is a search request" procedure. SKILL.md carries the
core rule — treat a cover/page photo as "find this book on Z-Library", never
identify it via web search; this reference holds the step-by-step flow:
reading the image, multi-volume photos, the zero-hit retry ladder, the
wanted.tsv registry check, and edition pinning.

## The flow

1. Read title and author off the image — the auto-description in the message
   usually already carries them; use your vision tool only if it missed them.
   Publisher/ISBN refine the match but are optional.
2. Run the normal preflight (binary + login), then
   `zlib search "<title> <author>" --json --count 10` and relay the results
   as a markdown table as usual. A photo showing several volumes is one
   search per volume (series title + level + author); the same copy recurs
   across result sets — dedupe by full `id` before presenting. When the
   photo covers only part of a known series, search the missing levels too
   and offer completing the set as a decision-card option. The site's broad
   series-title search cannot enumerate a series — it returns only noise
   bundles — so take the authoritative volume list from a web lookup
   (publisher announcement, encyclopedia entry) and search each volume by
   its own title.
3. Zero hits? Retry with the title alone, then with the title's
   other-language form if the book is a translation (Chinese ↔ English); the
   ISBN of either edition (cover, or a web catalogue lookup) also works as a
   query when every title form comes back empty. Then run an author-anchored
   query (author string + one series/subject word) before declaring the miss:
   it surfaces the author's other on-site books — offer those as separate
   near-substitutes, never as the target — and a hit proves the site indexes
   that author string, so the target's miss is real and the surfaced book
   becomes a protection item for the registry note.
   A catalogue snippet that truncates the ISBN (e.g. "978-7-122-26388-...") is
   still usable: compute the ISBN-13 check digit from the known 12 digits
   (alternate weights 1,3; check = (10 − sum mod 10) mod 10) and search the
   completed 13-digit number — a truncated anchor is not a missing one.
   Still nothing → run step 4's registry check before declaring the miss;
   only then say so plainly, and only then may you fall back to a web search
   to check whether the book exists at all.
   A title-only Chinese search that returns books sharing the SAME main title
   is still not a hit: common-word titles collide (同名异书), so anchor on
   subtitle/translator/publisher before treating any result as the target.
   When every variant misses a recent Chinese edition, the ISBN fallback may
   be impossible — brand-new titles are absent from public catalogues (the
   douban API can omit the ISBN field entirely), so an ISBN query cannot run:
   report "not found under N query variants" instead of asserting zero hits
   from a check you never executed.
   Zero hits on a book the web check shows was JUST published? Look for an
   author-sanctioned free full text before registering: authors of new
   academic books often host a fully matching preprint on their own site,
   and conference announcement pages quote the link (resolve shorteners with
   `curl -sL -o /dev/null -w '%{url_effective}'` before downloading).
   Delivering it costs no quota and serves the request now — still register
   the published edition in wanted.tsv afterward, with the preprint's local
   path and page count in the note, so the daily backfill hunts only the
   final version.
4. Before concluding a miss, check the user's wanted-book registry
   (`~/Z-Library/wanted.tsv`, TSV columns added/title/author/status/note;
   the zlib-book-backfill cron workflow — its skill lives at
   `~/.hermes/skills/zlib-book-backfill/` — re-searches `wanting` rows
   nightly): grep it by title keyword + author surname as soon as a search
   returns only 同名异书 —
   the title may already be tracked from an earlier cover photo. An existing
   `wanting` row means the book was already verified absent: never register
   it twice; run only the variant shapes its 补搜词 (re-search query) list
   still lacks (the web-verified ISBN, the other-language title), then patch
   the fresh findings into that row with your `patch` tool — edition anchors
   (publisher/ISBN/pages), corrected cover misreads, new 异书 hits as
   protection items (facts that keep the nightly re-search from repeating
   the same miss). A duplicate row makes the daily backfill chase the same
   missing book twice. When the registry grep hits a row by the SAME AUTHOR
   for a DIFFERENT book (common with prolific school-series authors — same
   author ≠ same series), the hit does NOT establish identity: verify
   title/publisher/series anchors, and if it is a different book register a
   new row with a cross-reference protection note ('勿与《异书名》<出版社
   年份>混淆，已另登记') in its note — the nightly re-search queries often
   include the author name, and without the note one book's stock can be
   substituted for the other's miss. Register a missing series one row PER
   volume — the title carries series name + volume, the note carries the
   series composition and cross-references the sibling rows — the nightly
   backfill matches per title, and a combined row cannot tell which volume
   a later hit actually completes.
5. Web search is for what the user explicitly asks later (reviews, ratings)
   — never for identifying the cover or finding where to download.

## Pinning the edition

Never claim an edition or author credit from a low-resolution cover photo —
vision reads hallucinate plausible names; when the edition matters, fetch the
candidates' `cover` images and compare them against the photo (the matched
copy's cover wins — but a listing thumbnail showing a different edition than
the photo does not disqualify a copy whose metadata (author/ISBN/publisher/
year) matches the target; acceptance then settles identity from the downloaded
file's own cover), and settle identity or translator disputes from the file's
own copyright page or the douban catalogue. Full depth — cover-fetch commands,
thumbnail-zoom rule, CIP-block precedence, douban mobile API recipe:
[edition-identity.md](edition-identity.md).