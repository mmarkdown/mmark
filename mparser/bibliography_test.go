package mparser

import (
	"testing"

	"github.com/gomarkdown/markdown/ast"
	"github.com/gomarkdown/markdown/parser"
	"github.com/mmarkdown/mmark/v2/mast"
)

func TestAnchorFromReference(t *testing.T) {
	ref := []byte(`<reference anchor='ts' target=''>
<front>
 <title>Old Possum's Book of Practical Cats</title>
   <author initials='TS' surname='Stearns' fullname='TS. Stearns'></author>
   <date/>
 </front>
</reference>`)

	got := string(anchorFromReference(ref))
	want := "ts"

	if got != want {
		t.Errorf("want %s, got %s, for input %s...", want, got, ref[:20])
	}
}

func TestReferenceHook(t *testing.T) {
	ref := []byte(`<reference anchor='ts' target=''>
<front>
 <title>Old Possum's Book of Practical Cats</title>
   <author initials='TS' surname='Stearns' fullname='TS. Stearns'></author>
   <date/>
 </front>
</reference>`)

	_, _, read := ReferenceHook(ref)
	if read != len(ref) {
		t.Errorf("want %d, got %d, for input %s...", len(ref), read, ref[:20])
	}
}

func TestCitationToBibliographyFirstType(t *testing.T) {
	tests := []struct {
		in                     string
		normative, informative string
	}{
		{"[@!RFC2119] and [@RFC2119]", "RFC2119", ""},
		{"[@RFC2119] and [@!RFC2119]", "", "RFC2119"},
		{"[@!RFC2119] and [@rfc2119]", "RFC2119", ""},
		{"[@!STD78@RFC5343] and [@STD78@RFC5343]", "RFC5343 STD78", ""},
		{"[@!RFC5343] and [@STD78@RFC5343]", "RFC5343", "STD78"},
	}
	for _, tc := range tests {
		doc := parser.NewWithExtensions(Extensions).Parse([]byte(tc.in))
		normative, informative := CitationToBibliography(doc)
		if got := anchors(normative); got != tc.normative {
			t.Errorf("%s: want normative %q, got %q", tc.in, tc.normative, got)
		}
		if got := anchors(informative); got != tc.informative {
			t.Errorf("%s: want informative %q, got %q", tc.in, tc.informative, got)
		}
	}
}

func anchors(bib ast.Node) string {
	if bib == nil {
		return ""
	}
	s := ""
	for i, c := range bib.GetChildren() {
		if i > 0 {
			s += " "
		}
		s += string(c.(*mast.BibliographyItem).Anchor)
	}
	return s
}
