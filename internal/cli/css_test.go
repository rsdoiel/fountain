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

package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/rsdoiel/fountain"
)

// -dump-css writes the built in style sheet and reads no input.
func TestFountain2htmlDumpCSS(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Fountain2html("fountain2html", []string{"-dump-css"}, strings.NewReader(""), &stdout, &stderr)
	if code != ExitOK || strings.TrimSpace(stdout.String()) != strings.TrimSpace(fountain.SourceCSS) {
		t.Errorf("exit %d, stderr %q, %d bytes of output", code, stderr.String(), stdout.Len())
	}
}

func TestFountain2htmlBoneyardFlag(t *testing.T) {
	defer func() { fountain.ShowBoneyard = false }()
	for _, c := range []struct {
		args []string
		want bool
	}{{nil, false}, {[]string{"-boneyard"}, true}} {
		var stdout, stderr bytes.Buffer
		code := Fountain2html("fountain2html", c.args, strings.NewReader("INT. A - DAY\n\n/* cut this */\n"), &stdout, &stderr)
		if code != ExitOK || strings.Contains(stdout.String(), "cut this") != c.want {
			t.Errorf("%v: exit %d, output %q, stderr %q", c.args, code, stdout.String(), stderr.String())
		}
	}
}
