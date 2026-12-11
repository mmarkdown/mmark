package man

import (
	"bytes"
	"strings"
	"testing"

	"github.com/mmarkdown/mmark/v2/lang"
	"github.com/mmarkdown/mmark/v2/mast"
)

func TestRenderThreeAuthors(t *testing.T) {
	r := NewRenderer(RendererOptions{Language: lang.New("en")})
	r.Title = mast.NewTitle()
	r.Title.Author = []mast.Author{
		{Fullname: "Alice Adams"},
		{Fullname: "Bob Brown"},
		{Fullname: "Carol Clark"},
	}

	var out bytes.Buffer
	r.RenderNode(&out, &mast.Authors{}, true)

	want := "Written by Alice Adams, Bob Brown and Carol Clark."
	if got := out.String(); !strings.Contains(got, want) {
		t.Errorf("rendered %q, want author line %q", got, want)
	}
}
