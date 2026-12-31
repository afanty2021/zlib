# Edition & identity: pinning, disputes, catalogue lookups

Depth for settling WHICH edition/copy a cover photo refers to, and identity
disputes (author/translator/ISBN). Load when the pictured edition matters, a
cover read looks wrong, or a Chinese catalogue lookup is needed. The always-on
core rule lives in SKILL.md: never claim an edition or author credit from a
low-res cover photo; the matched copy's own cover and the file's copyright
page outrank every vision read.

## Pinning the edition

A low-resolution cover photo does not reliably show edition or author credits —
vision reads hallucinate plausible names (a 2015 first edition was misread as
carrying the 2020 second edition's authors). If the edition matters, download
the candidate copies' `cover` images from the search results (fetch each
`cover` URL with curl using the configured `ZLIB_PROXY` value from
`~/.config/zlib/.env` as `-x`; confirm each file is a real JPEG with `file` —
an error page downloads fine and reads as HTML) and compare them against the
user's photo (cover photograph + printed authors) before claiming which edition
it is; report the matched copy's edition, not the photo's supposed one.

When a copy's listing metadata names a different author than its own cover
prints (uploaders stamp the series author on every volume), the author printed
on the copy's cover wins for attribution — note the metadata error in the
report instead of dropping the copy. This settles listing-vs-cover disputes
before download only: once the file is on disk, the copyright-page CIP block
below outranks every cover read, and it names the actual volume's author
where the cover still carries the series author.

When a copy's thumbnail disagrees with the photo on a design detail, zoom
before judging: re-read both images with a vision region crop over the disputed
area (series-name box, decorative strip). Thumbnail-level reads misreport
colors and garble small decorative text, and a false mismatch wrongly excludes
the right copy; matching fragments in the same order confirm same cover design.

A listing thumbnail can be another edition's cover entirely (uploader attached
the wrong image). A swapped thumbnail alone does not disqualify the copy: when
the listing's metadata (author/ISBN/publisher/year) matches the target, keep
the copy, note the thumbnail as mislabeled, and settle identity from the
downloaded file's own cover at acceptance.

A suspected ghost read — a small-text element (author line, publisher name,
badge text) that metadata contradicts — is settled by a vision region crop of
exactly that area on a high-DPI render (150 dpi, not the listing thumbnail).
The render comes from the downloaded file's cover page (`pdftoppm -png -r
150`), so this is an acceptance-time check: before download, treat a
metadata-contradicted small-text read as suspect and let the metadata stand —
do not download early just to settle it. On the render, if the area carries
no such text at all, the read was prior-injected hallucination, not a
misread, and the metadata stands. Small-text identity reads only count from a
high-DPI render; at thumbnail scale the model fills unreadable names and
imprints with plausible priors.

When the site has no copies to compare against (brand-new titles), verify the
small-text author/subtitle read against publisher catalogue or e-commerce
listings before registering — two independent vision reads of one low-res cover
both misread the author and subtitle of a Nov-2026 CITIC title ("郭华/逻辑" for
the real 朱宁/周期). Treat the message's auto-description as just another vision
read — a publisher name it took off a spine was flat wrong, overridden by two
independent web sources (publisher catalogue + e-commerce listing) agreeing on
title, author and ISBN.

When the vision tool itself is quota-blocked, don't stall: run local OCR
(`tesseract -l chi_sim+eng` on an upscaled copy) to pull enough title text for
the search, and settle publisher/ISBN from web catalogues, never from the
cover. Server-side capacity errors (e.g. 507 memory) usually clear on a plain
retry — retry once before falling back to OCR.

For PDFs already on disk, settle the edition from the file itself:
`pdftotext -f 1 -l 14` for the copyright year, and `zlib meta`, whose `title`
often carries an edition marker ("Grammar Explorer 3, 1e" = first edition).
For Chinese translated editions, settle translator/author-credit disputes from
the downloaded copy's 版权页 CIP block (作者/译者/ISBN/出版年), not by re-reading
the cover: similar-shaped characters (鼐/鼎-class pairs) get misread differently
on every vision pass of the same image, so repeated cover reads never converge
— the CIP block inside the actual file outranks all cover reads and confirms
the ISBN in one step.

Empty `pdftotext` output on every page means an image-based file (scan or
photo-to-PDF conversion — `pdffonts` lists no embedded fonts): verify identity
by rendering pages (`pdftoppm -png -r 50`) and vision-reading the cover plus
one interior page (title, translator credit, publisher, running head), and
flag at delivery that the copy has no text layer — no search/copy — offering
OCR conversion if a digital version is needed.

On a text-free scan the search result's `description` field is the identity
anchor: it is generated from the file's own bookmark TOC and carries printed
page numbers, so render two interior pages and check each sits at its
bookmark's printed page (printed page = PDF page − front-matter offset; scans
add ~10 unnumbered front-matter pages, so a PDF with more pages than the
catalogue's print count is normal, not bloated). `pdfinfo` Creator
"DuXiu/SuperStar" fingerprints a 读秀 library scan — expect no text layer and
verify watermarks visually; text-layer watermark grep is meaningless on it.
Classify the file with
`pdfimages -list` on one interior page — full-page bilevel (JBIG2/CCITT)
images mean a raster scan, no page images with sharp text mean vector
outlines — because a 300dpi bilevel scan renders crisp enough to pass as
native in a vision read. The local OCR recipe itself lives above, in the
vision-quota fallback paragraph.

Editor credits in author metadata ("Jenkins, Rob, editor") appear on
first-edition records too and do not indicate a new edition.

## Chinese catalogue lookups (douban mobile API)

Structured JSON without the desktop page's scraping friction: find the subject
id via the mobile search endpoint
`https://m.douban.com/rexxar/api/v2/search/book?count=5&q=<title+author>` with
the same browser `User-Agent` header — it returns `items[].target.id` plus
`has_ebook` per hit. The desktop `https://www.douban.com/search?cat=1001&q=`
URL answers with navigation chrome and no subject ids (verified dead end) — go
straight to the mobile search endpoint. Then fetch
`https://m.douban.com/rexxar/api/v2/book/<id>` with a browser `User-Agent`
header (a bare curl answers 400) for title, subtitle, press,
producer, pubdate, pages, price, translator and the full chapter catalog. The
chapter catalog doubles as an identity anchor (a translation maps
chapter-for-chapter onto its original), and it settles translator-name readings
that covers garble (similar characters like 泽/译). The API may omit the ISBN on
very new titles; when it does, an ISBN query on zlib cannot run. A brand-new
title whose douban record shows `has_ebook: false` and a null ISBN is confirmed
print-only — say so plainly when reporting the miss (纸质版在售、电子版未上架),
then register it in wanted.tsv anchored on the douban subject id plus the
variant queries already tried and their 补搜词, so the nightly backfill
re-searches without repeating the dead variants.

When the douban route stalls, web-search the bare ISBN string (or
`书名 作者 ISBN`): for recent simplified-Chinese titles the 百度百科 entry,
the douban subject page and megbook.com.tw (Taiwan simplified-Chinese
bookstore) between them settle publisher, publication date, page count and
list price. Treat a field as settled only when at least two independent
sources agree, and anchor searches and registry rows on the converged ISBN
rather than the cover-printed imprint — two vision reads of one low-res
cover can disagree on the publisher name while three catalogues agree on
one, and a misread brand/badge string (workshop names, series names) is a
wasted query, not an anchor.
