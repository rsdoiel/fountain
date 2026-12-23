// Copyright (C) 2026 R. S. Doiel
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.
package fountain

import (
	"strings"
	"testing"
)

// nonEmpty parses src and returns "Type|content" for every element that
// is not a blank line, and "key=value" for every title page field.
func nonEmpty(t *testing.T, src string) (title []string, body []string) {
	t.Helper()
	doc, err := Parse([]byte(src))
	if err != nil {
		t.Fatalf("Parse: %s", err)
	}
	for _, e := range doc.TitlePage {
		title = append(title, e.Name+"="+strings.TrimSpace(e.Content))
	}
	for _, e := range doc.Elements {
		if e.Type != EmptyType {
			body = append(body, e.TypeName()+"|"+e.Content)
		}
	}
	return title, body
}

func check(t *testing.T, name string, got, want []string) {
	t.Helper()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("%s:\n got %q\nwant %q", name, got, want)
	}
}

func TestTitlePageEndsAtBlankLine(t *testing.T) {
	cases := []struct {
		name, src   string
		title, body []string
	}{
		{"action after title", "Title: X\n\nShe waits.\n\n.ROAD\n",
			[]string{"Title=X"}, []string{"Action|She waits.", "Scene Heading|.ROAD"}},
		{"forced action after title", "Title: X\n\n!Bang.\n\n.ROAD\n",
			[]string{"Title=X"}, []string{"Action|!Bang.", "Scene Heading|.ROAD"}},
		{"no title page", "She waits.\n\nINT. A - DAY\n",
			nil, []string{"Action|She waits.", "Scene Heading|INT. A - DAY"}},
		{"transition opens the script", "CUT TO:\n\nEXT. B - DAY\n",
			nil, []string{"Transition|CUT TO:", "Scene Heading|EXT. B - DAY"}},
		{"multi-line value", "Title: X\nContact:\n\tA\n\t12: B\n\nShe waits.\n",
			[]string{"Title=X", "Contact=A\n12: B"}, []string{"Action|She waits."}},
		{"dash in a value", "Title: Big Fish - A Story\nAuthor: A\n\nShe waits.\n",
			[]string{"Title=Big Fish - A Story", "Author=A"}, []string{"Action|She waits."}},
		{"blank lines inside the title page", "Title: X\n\n\nAuthor: Written by\n\n      A. Writer\n\nDate: 1962\n\n===\n",
			[]string{"Title=X", "Author=Written by\n\nA. Writer", "Date=1962"}, []string{"Page Feed|==="}},
		{"colon in action after title", "Title: X\n\nShe says one thing: no.\n",
			[]string{"Title=X"}, []string{"Action|She says one thing: no."}},
	}
	for _, c := range cases {
		title, body := nonEmpty(t, c.src)
		check(t, c.name+" (title page)", title, c.title)
		check(t, c.name+" (body)", body, c.body)
	}
}

func TestTitlePageStringRoundTrip(t *testing.T) {
	doc, err := Parse([]byte("Title: X\n\nShe waits.\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := doc.String(), "Title: X\n\nShe waits."; strings.TrimRight(got, "\n") != want {
		t.Errorf("String():\n got %q\nwant %q", got, want)
	}
}

func TestSceneHeadingRules(t *testing.T) {
	headings := []string{
		"INT. A - DAY", "EXT ROAD", "EST. CITY", "INT./EXT. CAR", "INT/EXT CAR",
		"I/E. CAR", "int. a", ".ROAD", ".1 MAIN", "INT. A #12#",
	}
	for _, h := range headings {
		_, body := nonEmpty(t, "She waits.\n\n"+h+"\n\nHe runs.\n")
		if len(body) != 3 || body[1] != "Scene Heading|"+h {
			t.Errorf("%q should be a Scene Heading, got %q", h, body)
		}
	}
	others := []string{
		"Interrupted by a knock, she looks up.", "Extras fill the room.",
		"Establishing his alibi, he leaves.", "...and so on.", "..and so on.",
		"She waits - then leaves.",
	}
	for _, o := range others {
		_, body := nonEmpty(t, "INT. A - DAY\n\n"+o+"\n")
		check(t, o, body, []string{"Scene Heading|INT. A - DAY", "Action|" + o})
	}
}

func TestSceneHeadingNeedsBlankLineBefore(t *testing.T) {
	_, body := nonEmpty(t, "INT. A - DAY\n\nShe points at the sign.\nEXT ONLY.\n")
	check(t, "no blank before", body, []string{"Scene Heading|INT. A - DAY", "Action|She points at the sign.\nEXT ONLY."})
	// Sections, synopses and notes are not text, a heading may follow them.
	_, body = nonEmpty(t, "# Act One\nINT. A - DAY\n")
	check(t, "after a section", body, []string{"Section|# Act One", "Scene Heading|INT. A - DAY"})
}

func TestPlainContent(t *testing.T) {
	cases := []struct {
		t         int
		src, want string
	}{
		{ActionType, "!BANG\n!BOOM", "BANG\nBOOM"},
		{CharacterType, "@McCLANE", "McCLANE"},
		{LyricType, "~La\n~La la", "La\nLa la"},
		{SceneHeadingType, ".ROAD", "ROAD"},
		{SceneHeadingType, "...and so on.", "...and so on."},
		{TransitionType, "> CUT TO:", "CUT TO:"},
		{CenterAlignment, "> THE END <", "THE END"},
		{CenterAlignment, "> A <\n> B <", "A\nB"},
		{DialogueType, "~ is a tilde!", "~ is a tilde!"},
	}
	for _, c := range cases {
		e := &Element{Type: c.t, Content: c.src}
		if got := e.PlainContent(); got != c.want {
			t.Errorf("%s %q: got %q, want %q", e.TypeName(), c.src, got, c.want)
		}
	}
}

func TestCenteredHTMLHasNoMarkers(t *testing.T) {
	doc, err := Parse([]byte("INT. A - DAY\n\n> THE END <\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := doc.ToHTML(); !strings.Contains(got, `<div class="centered">THE END</div>`) {
		t.Errorf("markers left in: %s", got)
	}
}

// TestElementNameMatchesType: Name is what fountain2json reports, so it has
// to follow the type when the parser reclassifies an element.
func TestElementNameMatchesType(t *testing.T) {
	doc, err := Parse([]byte("INT. A - DAY\n\nINSERT - WALLET\n\nInside are initials.\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range doc.Elements {
		if e.Name != e.TypeName() {
			t.Errorf("%q: Name %q, type %q", e.Content, e.Name, e.TypeName())
		}
	}
}

// TestSpeechRunsToBlankLine: everything after a character name is dialogue
// or parenthetical until a blank line, including parentheticals that wrap.
func TestSpeechRunsToBlankLine(t *testing.T) {
	src := "REGGIE\nGoodbye, Sylvie,\nand thanks.\n(She turns toward the\nhouse)\nI want\nto get IN:\n(beat)\nNow.\n\nHe leaves.\n"
	_, body := nonEmpty(t, src)
	check(t, "speech", body, []string{
		"Character|REGGIE",
		"Dialogue|Goodbye, Sylvie,\nand thanks.",
		"Parenthetical|(She turns toward the\nhouse)",
		"Dialogue|I want\nto get IN:",
		"Parenthetical|(beat)",
		"Dialogue|Now.",
		"Action|He leaves.",
	})
}

func TestAllCapsWithoutDialogueIsAction(t *testing.T) {
	for _, line := range []string{"INSERT - WALLET", "FADE OUT."} {
		_, body := nonEmpty(t, "INT. A - DAY\n\n"+line+"\n\nShe waits.\n")
		check(t, line, body, []string{"Scene Heading|INT. A - DAY", "Action|" + line, "Action|She waits."})
	}
}

// TestSampleDog keeps the reported DOG speech from sample-05 reading as a
// character with dialogue.
func TestSampleDog(t *testing.T) {
	_, body := nonEmpty(t, "Small DOG approaches.\n\nDOG\nIt's not the watch.\n")
	check(t, "DOG", body, []string{"Action|Small DOG approaches.", "Character|DOG", "Dialogue|It's not the watch."})
}

func TestTitlePageValuesAreClean(t *testing.T) {
	src := "Title: Big Fish\nContact:\n\tACME\n\t12 Main St\nAuthor: Written by\n\n      A. Writer\n\nShe waits.\n"
	doc, err := Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range doc.TitlePage {
		got = append(got, e.Name+"="+e.Content)
	}
	want := []string{"Title=Big Fish", "Contact=ACME\n12 Main St", "Author=Written by\n\nA. Writer"}
	check(t, "values", got, want)

	back, err := Parse([]byte(doc.String()))
	if err != nil {
		t.Fatal(err)
	}
	got = nil
	for _, e := range back.TitlePage {
		got = append(got, e.Name+"="+e.Content)
	}
	check(t, "round trip of "+doc.String(), got, want)
}

func TestHTMLHasNoForcingMarkers(t *testing.T) {
	doc, err := Parse([]byte("!BANG\n\n.ROAD\n\n@McCLANE\nYippee.\n\n~La la\n\n> CUT TO:\n"))
	if err != nil {
		t.Fatal(err)
	}
	got := doc.ToHTML()
	for _, want := range []string{
		`<div class="action">BANG</div>`, `<div class="scene-heading">ROAD</div>`,
		`<div class="character">MCCLANE</div>`, `<div class="lyric">La la</div>`,
		`<div class="transition right-align">CUT TO:</div>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
}

// TestTwoSpacesKeepSpeechGoing follows fountain.io: an empty line inside a
// speech is written as two spaces.
func TestTwoSpacesKeepSpeechGoing(t *testing.T) {
	_, body := nonEmpty(t, "ANNA\nFirst.\n  \nSecond.\n\nShe leaves.\n")
	check(t, "speech", body, []string{"Character|ANNA", "Dialogue|First.\n  \nSecond.", "Action|She leaves."})
	// Outside a speech the same line is just blank.
	_, body = nonEmpty(t, "She waits.\n  \nINT. A - DAY\n")
	check(t, "action", body, []string{"Action|She waits.", "Scene Heading|INT. A - DAY"})
}

func TestHTMLHidesBoneyard(t *testing.T) {
	doc, err := Parse([]byte("INT. A - DAY\n\n/* cut this */\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := doc.ToHTML(); strings.Contains(got, "cut this") {
		t.Errorf("boneyard is visible: %s", got)
	}
	ShowBoneyard = true
	defer func() { ShowBoneyard = false }()
	if got := doc.ToHTML(); !strings.Contains(got, "cut this") {
		t.Errorf("boneyard missing with ShowBoneyard: %s", got)
	}
	if got := doc.String(); !strings.Contains(got, "/* cut this */") {
		t.Errorf("String() lost the boneyard: %q", got)
	}
}

// The two space line has to survive String() for the speech to read back.
func TestTwoSpacesRoundTrip(t *testing.T) {
	doc, err := Parse([]byte("ANNA\nFirst.\n  \nSecond.\n"))
	if err != nil {
		t.Fatal(err)
	}
	_, body := nonEmpty(t, doc.String())
	if len(body) != 2 || !strings.HasPrefix(body[1], "Dialogue|") {
		t.Errorf("speech broke on the way back: %q from %q", body, doc.String())
	}
}

// A line holding only spaces is not a character name.
func TestWhitespaceLineIsNotACharacter(t *testing.T) {
	_, body := nonEmpty(t, "She waits.\n\n     \nBOB\nHi.\n")
	check(t, "cue after spaces", body, []string{"Action|She waits.", "Character|BOB", "Dialogue|Hi."})
}

func TestHTMLPageSectionsBalance(t *testing.T) {
	doc, err := Parse([]byte("INT. A - DAY\n"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { AsHTMLPage, LinkCSS, InlineCSS = false, false, false }()
	for _, mode := range []struct{ page, link, inline bool }{
		{false, false, false}, {true, false, false}, {true, false, true},
	} {
		AsHTMLPage, LinkCSS, InlineCSS = mode.page, mode.link, mode.inline
		got := doc.ToHTML()
		open, closed := strings.Count(got, "<section"), strings.Count(got, "</section>")
		if open != closed || !strings.Contains(got, `<section class="fountain">`) {
			t.Errorf("%+v: %d opened, %d closed: %s", mode, open, closed, got)
		}
	}
}
