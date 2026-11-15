package tmpl

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMust_ParsesTemplates(t *testing.T) {
	tpl := Must()
	require.NotNil(t, tpl)
	// The embedded templates/ dir must contain at least portal.html and dict.html.
	assert.NotNil(t, tpl.Lookup("portal.html"), "portal.html template must exist")
	assert.NotNil(t, tpl.Lookup("dict.html"), "dict.html template must exist")
}

// Every user-facing page must ship the Vimium-style shortcuts (gi, j/k, ...).
func TestPagesIncludeVimKeys(t *testing.T) {
	tpl := Must()
	require.NotNil(t, tpl.Lookup("vimkeys"), `"vimkeys" block must be defined`)

	for _, page := range []string{"portal.html", "dict.html", "search.html", "words.html"} {
		t.Run(page, func(t *testing.T) {
			var buf bytes.Buffer
			require.NoError(t, tpl.ExecuteTemplate(&buf, page, nil))
			out := buf.String()
			assert.Contains(t, out, "<script data-vimkeys>")
			assert.Equal(t, 1, strings.Count(out, "data-vimkeys"), "script must be included exactly once")
		})
	}
}
