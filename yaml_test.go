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

// ToYAML encoded the document and then returned a different, empty slice.
func TestToYAML(t *testing.T) {
	doc, err := Parse([]byte("INT. A - DAY\n\nBOB\nHi.\n"))
	if err != nil {
		t.Fatal(err)
	}
	src, err := doc.ToYAML()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"INT. A - DAY", "BOB", "Hi."} {
		if !strings.Contains(string(src), want) {
			t.Errorf("missing %q in %q", want, src)
		}
	}
}
