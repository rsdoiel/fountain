# Changes

Reconstructed for v1.0.1 through v1.0.3 from the tags and the git history; maintained going forward.

## v1.0.6 — 2026-12-23

Several of these change how a script is read or what the programs write.

### Fixed

- The title page ends at a blank line, unless the next text is indented or is a known title key. A script that does not open with a `Key:` line has no title page. Before, opening action could be read as part of the title page.
- Transitions are recognised, and `> text <` is centered text (issue #2, pull request #3, from Dimitris Apostolou).
- A scene heading opens with `INT`, `EXT`, `EST` or `I/E` followed by `.`, `/` or a space, and does not follow script text without a blank line. A forced heading is `.` followed by a letter or digit. A spaced dash no longer makes a heading, and `...` is ordinary text.
- A speech runs to the next blank line, so the second and later lines of dialogue are no longer Action, and a parenthetical may wrap. A line of two spaces keeps the speech going.
- A line in all capitals with no dialogue, such as `INSERT - WALLET` or `FADE OUT.`, is Action. A line holding only spaces is no longer read as a character name.
- `String()` puts one blank line after the title page.
- `ToYAML()` returns the document; it returned nothing.
- HTML output has no forcing markers, and a `-page` document has balanced `section` elements.

### Changed

- Title page values are trimmed; `String()` writes `Key: value`, or indented lines under the key.
- **fountain2html** and `ToHTML` leave boneyard text out unless asked for.
- Go 1.27.5 is the minimum version (was 1.27.4).

### Added

- `Element.PlainContent()`, the content without forcing markers, and `IsSceneHeading()`.
- `ShowBoneyard`, and **fountain2html** `-boneyard` and `-dump-css`.
- A structure test for every sample in `testdata/`.

### Website


- **The documentation website is published for the Markdown web**, as opml, cmarkfind and cmarkbrowser are. `website.mak` lists the
  pages by name (`PAGE_ORDER`) and builds an HTML page beside each Markdown page with a `<link rel="alternate"
  type="text/markdown">` to its Markdown, `index.md` (a copy of `README.md`, the page a BonBon browser asks for) and
  `/.well-known/toc.opml`, written by the new `toc.bash`; `.nojekyll` keeps GitHub Pages from hiding it. The manual pages and
  the install notes start with YAML front matter so each has a distinct title in the table of contents, and the help text of
  the three programs starts with the same YAML (it started with a pandoc `%` title block that a CommonMark reader shows as
  text); `-help` output changes accordingly. `links-to-html.lua` rewrites only links to the site's own pages. Links inside the
  Markdown pages are `.md` links (`user-manual.md` linked to `index.html`; `testdata.md` linked to `fountain.io` as a relative
  path; `README.md` linked to the unpublished `TODO.md`). `site_test.go` keeps it so.

## v1.0.5 — 2026-11-28

### Changed

- Go 1.27.4 is the minimum version (was 1.27.3): the release is built with 1.27.4, and `check-go-version` requires the minimum to be the highest Go the release is built with.
- `release.bash` and `release.ps1` resume an interrupted draft release (workspace DR-0013, proposed): run the script again and it
  uploads only the files the draft does not already hold, replacing one whose SHA-256 differs. A published release, or a draft
  for another commit, still stops it. `release.ps1` also takes the DR-0012 flow. `release_test.go` drives `release.bash` with a
  stand-in `gh`. `release.ps1` has not been run: there is no PowerShell on harvey.
- `TODO.md` records four parser bugs found through osf's `txt2osf`: transitions read as Action, `INT`/`EXT` prefixes matching
  ordinary words, `..` read as a forced scene heading, and forcing markers and title page whitespace left in the values.
  None is fixed yet.

## v1.0.4 — 2026-11-18

### Changed

- **The licence is the GNU Affero General Public License, version 3 or (at your option) any later version, throughout.**
  `LICENSE` and `codemeta.json` have said so since v1.0.2 (2024-05-20), but the headers of `fountain.go` and
  `fountain_test.go` still carried the BSD 2-Clause text of v1.0.1 and earlier, and no release note recorded the
  change. The headers now carry the AGPL notice, and `LicenseText` (shown by `-license`) is the AGPL text. v1.0.1 and
  the releases before it remain available under the BSD 2-Clause licence they were published with.
- **The three programs follow the workspace command line conventions.** Exit codes follow workspace DR-0003: 2 for a bad
  command line (an unknown option, a bad value, a surplus argument), 65 for input that is not a Fountain document, 66 for
  a missing input, 73 for an output that cannot be created, 74 for a read or write failure, 77 for a permission refusal.
  Before, every failure exited 1. An error is one line on standard error prefixed with the program name; `-quiet` drops
  the message and keeps the code. A script that tested for exit status 1 must test for non-zero.
- `-h`, `-l` and `-v` join `-help`, `-license` and `-version`; `-input`, `-output` and `-nl` are long and short spellings
  of `-i`, `-o` and `-newline`. The input and output may be given as the first and second argument; a third argument is
  an error (before, it was ignored). `-help`, `-license` and `-version` answer before any file is opened.
- Help text is Markdown in the man page structure with an EXIT STATUS section, kept in `internal/cli/helptext.go`; the
  command code moved to `internal/cli`. The `*.1.md` pages are generated from it by `make`.
- Go 1.27.3 is the minimum version. The Makefile gained `check-go-version` and `check-committed`; a release is built from a
  clean, pushed commit (workspace DR-0012); `release.bash` takes `--dry-run`; the armv7l target and the website's
  pagefind search are gone.

### Fixed

- **`fountain2html -o FILE` wrote the HTML to standard output and left FILE empty.** It now writes FILE.

The parser and the package API are unchanged from v1.0.3.

## v1.0.3 — 2026-10-17

- Boneyards (`/* ... */`, one line or several) are parsed as `Boneyard` elements; before, a one-line boneyard read as Action
  and the lines of a multi-line one as Character, Dialogue and Action.
- Scene headings carry their number (`INT. KITCHEN - DAY #12A#`) in the new `Element.SceneNumber`; the JSON output has
  `scene_number`. New `BoneyardText` returns the text between the delimiters.

## v1.0.2 — 2024-05-20

- Changed the licence from BSD 2-Clause to AGPL-3.0-or-later (`LICENSE`, `codemeta.json`).

## v1.0.1 — 2024-03-09

- BSD 2-Clause licence.
