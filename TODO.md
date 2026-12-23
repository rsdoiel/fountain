
# Action Items

## Bugs

+ [x] Transition follow by transition at end of script treats the second transition as action, see sample-05.fountain, noticed in HTML output
    + A: OK, the line begins with "!" so it should be "Action"
+ [x] sample-05.fountain has the character "DOG" line identified as "dialogue"
    + Checked 2026-12-23: already reads as Character and Dialogue; a test keeps it so.
+ [x] sample-07.fountain (charade) has parenthiticals sprinkled in the dialogue, need to support this.  It meakes some dialog show up as Action in the JSON stream.
    + Done 2026-12-23: a speech runs to the next blank line, so the second and later lines of dialogue are no longer Action, and parentheticals may wrap.


+ [x] Transitions are almost never recognised: `CUT TO:`, `> CUT TO:` and `DISSOLVE TO:` between blank lines come out as Action (found 2026-11-18 while testing osf's `FromFountain`)
    + Cause: in the type switch (around fountain.go:795-810) `isAction` runs before `isTransition`, and `isAction` is true for any line that is not a heading, character, dialogue or parenthetical, so `isTransition` is only reached for lines `isAction` rejects. `FADE OUT.` comes out as General Text.
    + Expected (fountain.io syntax): an uppercase line ending in `TO:` with blank lines around it is a Transition; a line starting with `>` (and not ending in `<`) is a Transition; `> text <` is centered Action, not a Transition (`isTransition` calls both Transition).
    + Reproduce: `INT. A - DAY`, blank, `Hello there.`, blank, `CUT TO:`, blank, `EXT. B - DAY`. Test first, per workspace DR-0007.
    + Done 2026-12-23 (PR #3, issue #2). Centered text is now typed `Center`. `FADE OUT.` is still General Text, see below.
+ [x] `isSceneHeading` takes any line that starts with `INT`, `EXT` or `I/E`, after upper-casing, so ordinary action is read as a Scene Heading: `Interrupted by a knock, she looks up.` and `Extras fill the room.` both come out as Scene Heading (found 2026-11-18)
    + Expected: the prefix must be followed by `.`, ` ` or `/` (`INT.`, `EXT `, `INT./EXT.`, `I/E.`) and the line must follow a blank line.
    + Done 2026-12-23. `EST` added; the ` -` rule (any line with a spaced dash was a heading) is removed. A heading not opening with INT, EXT, EST or I/E now needs the forcing `.`.
+ [x] A line that starts with `..` or `...` is read as a forced Scene Heading, because `isSceneHeading` accepts any leading `.`: `...and so on.` and `..and so on.` come out as Scene Heading (found 2026-11-18)
    + Expected: a forced heading is `.` followed by a letter; `..` and `...` are ordinary text (Action).
    + Done 2026-12-23.
+ [x] Forcing markers (`!`, `@`, `~`, `.`, `>` and `<`) stay in `Element.Content` (by design, like the scene number); consumers have to strip them. **osf** strips them in `FromFountain` since 0.0.10 (`stripForcedMarker`). Decide whether fountain should offer one function for this (like `BoneyardText`) so **fdx**, **osf** and **scripttool** share the rules.
    + Done 2026-12-23: `Element.PlainContent()`, used by **fdx** and **osf**. **scripttool** has not been checked for its own stripping.
+ [x] Title page values keep the whitespace after the key and the indentation of multi-line values (`" TITLE"`, `"\n\tContact\n\tinformation\n\n"`); **osf** trims them in `FromFountain` since 0.0.10 (`titleLines`). Decide whether `Parse` should return clean values.
    + Done 2026-12-23: `Parse` returns trimmed values and `String()` writes `Key: value`, or indented lines under the key.
+ [x] The title page did not end at a blank line, so opening action (or a whole script with no title page) was read as title page text (fixed 2026-12-23). It now ends at a blank line unless the next text is indented or a known title key.
+ [x] An element reclassified as General Text kept the Name `Character` in `fountain2json` output (fixed 2026-12-23).
+ [x] A lone all-caps line with a blank line after it (`INSERT - WALLET`) becomes General Text; fountain.io reads it as Action.
    + Done 2026-12-23: it is Action.
+ [x] `FADE OUT.` comes out as General Text.
    + Done 2026-12-23: it is Action, as fountain.io reads it. Write `> FADE OUT.` for a Transition.
+ [x] **fountain2html** still shows the `!`, `@`, `~` and `.` forcing markers; use `PlainContent()`.
    + Done 2026-12-23.
+ [x] A line of two spaces inside a speech should keep the speech going (fountain.io); it ends it.
    + Done 2026-12-23. A whitespace-only line was also read as an empty Character name, hiding the cue after it; fixed.

## Next (v0.1.0)

+ [x] Check whether the boneyard and scene-number changes (added for the knowledge module's story support, 2026-10-17) have parallels in the other screenplay-format modules and in **scripttool**, which wraps them:
    + **fdx**, **osf** and **scripttool**: do their Fountain conversions drop, keep or mangle a `/* ... */` boneyard now that **fountain** types it as `BoneyardType`? Do they carry `Element.SceneNumber` (FDX `Number` attribute on a scene heading, OSF scene numbers, FadeIn) into and out of Fountain's `#12A#`?
    + Each of them pins an older **fountain** (scripttool v1.0.1, fdx v1.0.1); run their tests against the new release before bumping.
    + Checked 2026-10-17 with **scripttool** built against the local **fountain** 1.0.3: the existing tests of **fdx**, **osf** and **scripttool** pass with it. A Fountain → FDX → Fountain round trip keeps a boneyard, one line or several, as plain text (in FDX and OSF it becomes a visible paragraph, as it did when it was read as Action), and keeps a scene number only inside the heading text (`... #12A#`). **fdx** now writes the scene's FDX `Number` attribute from `Element.SceneNumber` and reads it back (2026-10-20, fdx `Number` attribute commit; unreleased). **osf** has no per-scene number (numbering is a document setting), so there is nothing to carry. Decided 2026-10-20: a boneyard stays a visible paragraph in FDX and OSF (lossless, round-trips as text, prints). A hidden note was considered and not done because it cannot be tested here: Final Draft shows a ScriptNote as a margin marker and leaves it out of print, but no sample FDX holds an anchored note to learn its XML from; OSF has a `<para note="...">` attribute (see `osf/testdata/OSF-2.0.xml`) whose display in Fade In is unverified, and a boneyard would need a rule for which paragraph carries it. Revisit if a Final Draft file with a ScriptNote or a Fade In install becomes available.
    + Closed 2026-12-23: checked and decided as recorded above.
+ [x] **fountain2html**: boneyard text is written into the page as `<div class="boneyard">`, so cut material is visible; decide whether it should be hidden by default, as Notes and Synopses are
    + Done 2026-12-23: hidden by default; `-boneyard` or `ShowBoneyard` includes it.

+ [x] Add test to check to validate parse structure of each `testdata/*.fountain` file
    + Done 2026-12-23: `structure_test.go` and `testdata/*.structure`.
+ [ ] Add demo of using **fountain2json** for creating a script report
+ [x] `ToHTML` with `-page` wrote unbalanced `<section>` tags, one spelled `<sectiom>` (fixed 2026-12-23).
+ [ ] Improve **fountainfmt** pretty print options
+ [ ] handle unlabeled title pages
    + Since 2026-12-23 a title page must open with a `Key:` line, as fountain.io says; unlabeled text is script.
+ [x] Write and **fountain2html**
+ [x] Add CSS dump option for **fountain2html** 
    + Done 2026-12-23: `-dump-css`.
+ [ ] Add option to render [scrippets](https://fountain.io/scrippets) compatible HTML and CSS


## Someday, Maybe

+ [ ] Add support for Markdown front matter for additiona metadata processing
+ [ ] handle general text (outside of notes, boneyard)
    + this could be handled like front matter in Markdown
+ [ ] definable heading prefixes
+ [ ] reports on screenplay 
+ [ ] fountain2pdf

## Completed

+ [x] Write Parse(src []byte) returning a Fountain Struct and error
+ [x] word wrap for dialogue


## Modernization (2026-11-16)

To match the workspace standard (knowledge and opml are the models; Go 1.27.3 across repositories). Do one repository at a time; run the tests and `make -n release` after each step.

- [x] Go 1.27.3: change `go 1.26.4` in go.mod, the `Go >=` lines in codemeta.json, README.md and INSTALL.md; run `go mod tidy`, `go vet ./...` and the tests.
- [x] Makefile: add `check-go-version` (go.mod, codemeta.json and the Go in use agree); `check-release` calls it.
- [x] Drop the armv7l target and 32-bit Pi wording (dropped 2026-10-27).
- [x] release.ps1: take knowledge's (existing-draft check, checksums).
- [x] Port workspace DR-0012 (2026-11-18): `check-committed`, `release` without `generate`, `release.bash` with `--dry-run` that commits and pushes nothing, `makefile_test.go`.
- [x] CLI to the workspace practice (2026-11-18): `internal/cli` behind 12-line mains, `helptext.go` with the man page structure and EXIT STATUS, DR-0003 exit codes, `-h/-l/-v`, `cli_exit_test.go`. Fixed `fountain2html -o` writing to standard output. Not done: a `--json` error mode (DR-0011); fountain2json's output is JSON but it has no JSON error mode, as with opml2json.

## GitHub

- [x] issue #2 Transitions are read as Action; "> text <" is read as a Transition
          ### What happens

      `Parse` almost never returns a Transition. `CUT TO:`, `DISSOLVE TO:` and `MATCH CUT TO:` between blank lines come out as Action. So does a forced `> CUT TO:` when the line is not all upper case. A centered `> THE END <` comes out as a Transition.

      This is the item already in TODO.md ("Transitions are almost never recognised"). I'm filing it because it shows up through scripttool. A 94-page Fade In 5.0.15 script has 139 transitions, and `fadein2fdx` turns every one of them into an Action paragraph. osf writes them as `CUT TO:` lines, and `fountain.Parse` reads those lines as Action.

          ### Cause

      TODO.md has it right: in `getLineType`, `isAction` runs before `isTransition`, and `isAction` is true for any line that is not a heading, character, dialogue or parenthetical. `isCenterAlignment` is last in the switch, so `> text <` reaches `isTransition` first (or is read as a Character).

          ### Reproduce

      ```
      INT. A - DAY

      Hello there.

      CUT TO:

      EXT. B - DAY
      ```

      `CUT TO:` is `ActionType`.

          ### Expected (https://fountain.io/syntax#transition)

          - An upper-case line ending in `TO:`, with an empty line before and after it, is a Transition.
          - A line starting with `>` is a Transition, unless it also ends with `<`, which makes it centered text.

      A fix follows as a PR.
