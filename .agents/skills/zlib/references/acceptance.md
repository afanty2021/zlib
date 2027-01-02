# Download acceptance checks

The full acceptance checklist for files this skill downloads. SKILL.md
carries the core rules; this reference holds the deep procedures — run the
relevant section before reporting a download as good.

## Downloaded PDFs

Sample several interior pages with `pdftotext` and strip obvious watermark
strings before judging: output that is non-empty but only repeats an uploader
stamp (a name/handle overlaid on every page) means the pages are images —
`pdffonts` confirms it when the only listed font is a non-embedded
base/stamp font instead of the book's real embedded fonts. Never judge from
pages 1–3 alone: first pages often carry only the stamp. Pick sample page
numbers from `pdfinfo`'s `Pages` line — an out-of-range `-f N` returns empty
text that mimics a blank or broken page, so a guessed page past the end
invalidates the sample, not the file; and a bibliography page's word-per-line
dump is normal typesetting, not broken text.
Then render one interior page (`pdftoppm -png -r 60`) and vision-read it for
sharpness, skew, cropped margins and watermark visibility before calling the
delivery good. Header numerals (page/chapter numbers) garble at 60 dpi — when a
render's chapter or page number contradicts the TOC, re-render that header at
higher dpi or region-crop it before declaring a mismatch; the TOC page-range
agreement outranks a single low-dpi misread. When a vision read reports a suspected missing figure (a
lead-in like 「图示如下：」 followed by blank space), render the NEXT page before
flagging incompleteness — re-typeset PDFs routinely break figures across page
boundaries. Treat watermark-string grep hits as stamps only when they repeat
across pages; single hits of ordinary words ('removed', 'bookmark') inside
flowing prose are false positives, not watermarks. Before counting a stamp's
spread, inspect the actual matched lines: a broad substring alternative in the
grep pattern (e.g. `anna`) inflates the hit count with name collisions
(Hannah, Annan, Hanna) that look like 'repeats across pages' but are distinct
words — classify a stamp only by the FULL stamp string repeating, and grep the
specific stamp string rather than a generic substring. Stamp strings are often
obfuscated to dodge grep (an internal space inside the brand word), so when a
page dump shows a stamp, strip whitespace from pdftotext output before
counting occurrences — a plain grep of the visible string can return zero on
a stamped file. When a stamp does repeat,
measure its spread (`pdftotext file.pdf - | grep -ci '<stamp>'` against the
page count) and classify it: when real book text accompanies the stamp, a
text-layer footer promo ad on a re-typeset PDF is cosmetic — report it, don't
disqualify the copy or spend quota re-downloading; a dump that carries only
the stamp is the image-pages case above, not a cosmetic one. When the same title was also delivered as EPUB, check the EPUB
for the same stamp (extract with `unzip` and `grep -r` for the stamp string;
the EPUB copy is often clean) and tell the user which format is the clean read. Judge the text layer only with `pdftotext` on sampled pages: a chat-side
document reader can reject a clean re-typeset PDF with a 'needs OCR' error
because cover and figure-heavy pages yield little extracted text — that
heuristic does not override a passing pdftotext sample. Report a scan copy as
viewable/printable but not searchable (no
text layer → no search/copy), note the watermark, and offer local OCR conversion
rather than spending quota on another copy of the same scan. Poppler may emit
one 'Unknown segment type in JBIG2 stream' warning per rendered page on
DuXiu-sourced scans while every page still renders correctly — treat repeated
warnings alone as noise, and disqualify only after a rendered page visibly
fails (verified 2026-12-29: the volume-4 file logged one warning per page
while every sampled page rendered intact). Listing page counts are approximations of the print edition on any PDF — even a
clean publisher PDF runs a few pages off the listing (blank back pages, differing
front matter), so never declare truncation from a count mismatch alone; judge by
structure anchors. For Chinese platform e-book PDFs (方正阿帕比/Apabi watermark), the file is re-typeset, so the PDF page count can be roughly half the site's print page count with content complete — judge completeness by structure anchors (CIP/版权页, 简介/目录, one interior sample from each chapter or dialogue, a natural closing page), never by matching page counts; the watermark may be faint and confined to a few pages, so render the cover and a couple of interiors before claiming its presence or absence. On a scan with no text layer, skip per-chapter anchor sampling and use the TOC↔body mutual check instead: render the last 目录 page and the last book page — the TOC's final chapter and its start page must cover the body's closing page. Confirm with the page-offset check: PDF page index minus printed page number must stay constant across every sampled anchor (TOC, interior, closing); a drifting offset means pages were inserted or dropped mid-scan even when both endpoints look intact.

## Anna's Archive / DuXiu collection PDFs

`pdfinfo` Creator `DuXiu/SuperStar` files append generated metadata pages at
the very end — a 'Document generated by Anna's Archive' note page plus a JSON
stats block. Run the natural-closing check on the last BOOK page before that
tail, not the literal final PDF page; read the stats as a completeness anchor
(`book_page_count_found` = `book_page_count_max`,
`pdf_generation_missing_pages: false`). Whole-document `pdftotext | wc -c`
returning only formfeeds plus that note is the no-text-layer signature:
lossless image scan, no per-page watermark — report as viewable/printable but
not searchable.

## Downloaded EPUBs

`file` must report EPUB and `unzip -t` must pass — an EPUB is a zip, and a
truncated download still shows a plausible size. `zlib meta` must return the
expected title/author/ISBN plus the embedded `zlib-id`. Uploader EPUB metadata is often
broken (a UUID as title, `Unknown` authors): repair before delivering via the
metadata skill — `zlib meta "<file>" --fetch --isbn <edition isbn> --json`, take
the score-1 `match: isbn` candidate's fields, embed the catalogue cover (fetch
the cover image with a browser User-Agent and Referer header — catalogue CDNs
reject bare curls) and `--rename`; set title/authors on the PDF twin too (PDF
metadata stores title/authors/tags/description only). Verify completeness
structurally, not by size: `unzip -p file.epub '*.ncx' | grep -o '<text>[^<]*</text>'`
dumps the table of contents (an EPUB 3 may ship no `.ncx` at all — then dump
the nav document instead: `unzip -p file.epub '*nav*.xhtml'`) — match its
chapter count and titles against the known TOC (for a translation, against
the original's chapters). A degenerate ncx (one nav point, e.g. only「开始」)
is not proof of truncation: judge completeness by full-text head/tail anchors
(front-matter first lines, the final page number / afterword closing) against
the sibling PDF or the original's ending instead.