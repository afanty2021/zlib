# Decision-card rules

The full rules for the pre-download decision card. SKILL.md carries the core
rule — quota-consuming downloads need the user's explicit pick, so present a
card before downloading and leave quota untouched while it is unanswered;
this reference holds the card-building rules: the quota quote, timeout and
suspend behavior, same-title-different-author handling, translation/original
bundles, compare-and-keep-best, and delivery consequences.

**Quota-consuming downloads need the user's explicit pick.** Even when one copy is
clearly best, present a decision card before downloading — candidate table (format/
size/quality/pages), the quota cost (quote the LIVE `daily_remaining` from
`zlib profile --json`, never the account's daily limit — the limit ignores
downloads already spent today and overstates what a bundle can afford),
recommended option first (a clarify question
works well) — and download only what the user picks; leave quota untouched while
the question is unanswered. If the clarify card times out, suspend: report that
the card stands with quota untouched and execute when the user confirms by
option number in chat — do not re-ask immediately and do not auto-execute the
recommended default. Never list a same-title different-author book
(同名异书) as an option on the card even when its copies are better rated or
more numerous — the pictured author line is the anchor; mention it at most as
a footnote, never as a substitute choice. Include the multi-format/dual-edition bundle as one of
the choices: each file costs one quota, and the user often keeps both formats of
one edition side by side. When the pictured edition is a recent translation
missing from the site but the original-language edition is in stock, put BOTH
outcomes on one card: the original's format options, and whether to register
the missing translation for the daily backfill. When the pictured translation
IS in stock, still search the original-language title once before building the
card and list the original's copies as separate choices (translation /
original / both) — this user reads translated academic and teaching books side
by side with their originals and often takes both. When only an EARLIER edition
of the original is in stock — the common shape for a just-revised title — put its
copy choices on the card labelled as the earlier edition, alongside the
registration choice; the user decides whether the older edition serves or only
the current one counts. Registration stays a user
choice on the card — never auto-register a translation the user may be happy
to read in the original. On WeCom a file over 20 MB cannot be attached in chat,
so each option carries its delivery consequence on the card itself (big scans
land in the local downloads folder for desktop reading; in-chat delivery means
a ≤20 MB copy or a follow-up split) — never as a post-pick surprise.

When several copies of the SAME edition are in stock (same publisher/year/edition string, differing only in size and uploader metadata), put a compare-and-keep-best option on the card: download the two most promising copies, acceptance-check both, keep the better one and delete the inferior — the option's own wording is what authorizes that deletion, so state the delete consequence on the card itself. Pick the keeper on scan quality, never on listing metadata: compare resolution via `pdfinfo` Page size in points (larger = higher-res scan) and text-layer cleanliness via `pdftotext` on the front-matter and blurb pages (OCR garble there means a noisy OCR layer throughout the file). A listing's missing author credit or ISBN does not disqualify a copy — verify the edition from the file's own copyright page and repair the winner's metadata with `zlib meta` after picking; broken listing metadata alone never justifies spending quota on a third copy.