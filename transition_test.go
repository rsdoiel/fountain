// Copyright (C) 2017-2026 R. S. Doiel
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

// typeOf parses src and returns the type of the first element whose
// content, trimmed, equals content.
func typeOf(t *testing.T, src string, content string) (int, bool) {
	t.Helper()
	doc, err := Parse([]byte(src))
	if err != nil {
		t.Fatalf("Parse: %s", err)
	}
	for _, elem := range doc.Elements {
		if strings.TrimSpace(elem.Content) == content {
			return elem.Type, true
		}
	}
	return 0, false
}

// TestTransitions follows https://fountain.io/syntax#transition: an upper
// case line ending in "TO:", with an empty line before and after it, is a
// Transition, and so is any line forced with a leading ">" (unless it also
// ends in "<", which centers it).
func TestTransitions(t *testing.T) {
	cases := []struct {
		name    string
		src     string
		content string
		want    int
	}{
		{"TODO.md reproduction", "INT. A - DAY\n\nHello there.\n\nCUT TO:\n\nEXT. B - DAY\n", "CUT TO:", TransitionType},
		{"DISSOLVE TO:", "INT. A - DAY\n\nShe waits.\n\nDISSOLVE TO:\n\nEXT. B - DAY\n", "DISSOLVE TO:", TransitionType},
		{"MATCH CUT TO:", "INT. A - DAY\n\nShe waits.\n\nMATCH CUT TO:\n\nEXT. B - DAY\n", "MATCH CUT TO:", TransitionType},
		{"Greek scene after it", "ΕΣΩ. ΣΠΙΤΙ - ΜΕΡΑ\n\nΠεριμένει.\n\nCUT TO:\n\n.ΕΞΩ. ΔΡΟΜΟΣ - ΝΥΧΤΑ\n", "CUT TO:", TransitionType},
		{"forced with >", "INT. A - DAY\n\nShe waits.\n\n> CUT TO:\n\nEXT. B - DAY\n", "> CUT TO:", TransitionType},
		{"forced lower case", "INT. A - DAY\n\nShe waits.\n\n>Burn to white.\n\nEXT. B - DAY\n", ">Burn to white.", TransitionType},
		{"last line of the script", "INT. A - DAY\n\nShe waits.\n\nCUT TO:\n", "CUT TO:", TransitionType},
		{"lower case is action", "INT. A - DAY\n\nShe waits.\n\nCut to:\n\nEXT. B - DAY\n", "Cut to:", ActionType},
		{"forced action", "INT. A - DAY\n\nShe waits.\n\n!CUT TO:\n\nEXT. B - DAY\n", "!CUT TO:", ActionType},
		{"no empty line before", "INT. A - DAY\n\nShe waits.\nCUT TO:\n\nEXT. B - DAY\n", "She waits.\nCUT TO:", ActionType},
		{"no empty line after", "INT. A - DAY\n\nShe waits.\n\nCUT TO:\nThe door opens.\n\nEXT. B - DAY\n", "CUT TO:\nThe door opens.", ActionType},
		{"centered is not a transition", "INT. A - DAY\n\nShe waits.\n\n> THE END <\n", "> THE END <", CenterAlignment},
	}
	for _, c := range cases {
		got, ok := typeOf(t, c.src, c.content)
		if !ok {
			t.Errorf("%s: no element %q", c.name, c.content)
			continue
		}
		if got != c.want {
			t.Errorf("%s: %q is %s, want %s", c.name, c.content, typeName(got), typeName(c.want))
		}
	}
}

// TestTransitionKeepsDialogue checks that recognising transitions does not
// change how the character and dialogue around them are read.
func TestTransitionKeepsDialogue(t *testing.T) {
	src := "INT. A - DAY\n\nANNA\nHello there.\n\nCUT TO:\n\nEXT. B - DAY\n\nBEN\n(quietly)\nHi.\n"
	want := map[string]int{
		"ANNA":         CharacterType,
		"Hello there.": DialogueType,
		"CUT TO:":      TransitionType,
		"BEN":          CharacterType,
		"(quietly)":    ParentheticalType,
		"Hi.":          DialogueType,
	}
	for content, wantType := range want {
		got, ok := typeOf(t, src, content)
		if !ok {
			t.Errorf("no element %q", content)
			continue
		}
		if got != wantType {
			t.Errorf("%q is %s, want %s", content, typeName(got), typeName(wantType))
		}
	}
}
