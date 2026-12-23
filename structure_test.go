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
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite testdata/*.structure")

// TestSampleStructure compares how every sample parses, one element per
// line, with its recorded structure. Run "go test -run SampleStructure
// -update ." after an intended parser change and review the diff.
func TestSampleStructure(t *testing.T) {
	samples, err := filepath.Glob("testdata/*.fountain")
	if err != nil || len(samples) == 0 {
		t.Fatalf("no samples: %v", err)
	}
	for _, sample := range samples {
		doc, err := ParseFile(sample)
		if err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		for _, e := range doc.TitlePage {
			fmt.Fprintf(&b, "%s\t%s\t%q\n", e.TypeName(), e.Name, e.Content)
		}
		for _, e := range doc.Elements {
			fmt.Fprintf(&b, "%s\t%q\n", e.TypeName(), e.Content)
		}
		name := strings.TrimSuffix(sample, ".fountain") + ".structure"
		if *update {
			if err := os.WriteFile(name, []byte(b.String()), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		want, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		got, wantLines := strings.Split(b.String(), "\n"), strings.Split(string(want), "\n")
		for i := 0; i < len(got) || i < len(wantLines); i++ {
			g, w := "", ""
			if i < len(got) {
				g = got[i]
			}
			if i < len(wantLines) {
				w = wantLines[i]
			}
			if g != w {
				t.Errorf("%s differs at line %d:\n got %s\nwant %s", sample, i+1, g, w)
				break
			}
		}
	}
}
