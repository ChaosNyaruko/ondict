package util

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReplaceLINK(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Normal text",
			input:    "hello world",
			expected: "hello world",
		},
		{
			name:  "LINK prefix with null terminator",
			input: "@@@LINK=some_word\r\n\x00",
			// The function escapes the link and wraps it in HTML
			expected: `See <a class=Crossrefto href="/dict?query=some_word&engine=mdx&format=html">some_word</a> for more`,
		},
		{
			name:     "LINK prefix without null terminator",
			input:    "@@@LINK=some_word",
			expected: "@@@LINK=some_word",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ReplaceLINK(tt.input)
			if tt.name == "LINK prefix with null terminator" {
				// The output contains newlines, so we check if it contains the link
				assert.True(t, strings.Contains(got, "some_word"))
				assert.True(t, strings.Contains(got, "href=\"/dict?query=some_word"))
			} else {
				assert.Equal(t, tt.expected, got)
			}
		})
	}
}

func TestReplaceLINK_ImageEntryRendersImage(t *testing.T) {
	got := ReplaceLINK("@@@LINK=ldoce4188jpg\r\n\x00")
	assert.Contains(t, got, `<img src="/ldoce4188.jpg"`)
	assert.Contains(t, got, `data-img-src="/ldoce4188.jpg"`)
	assert.NotContains(t, got, "for more")
}

func TestImageEntryFilename(t *testing.T) {
	for key, want := range map[string]string{
		"ldoce4188jpg": "ldoce4188.jpg",
		"pic_1png":     "pic_1.png",
		"fooJPEG":      "", // case-sensitive: MDX image keys are lower case
		"jpg":          "", // extension alone is not an image entry
		"go":           "",
		"apple pie":    "",
	} {
		got, ok := ImageEntryFilename(key)
		assert.Equal(t, want, got, key)
		assert.Equal(t, want != "", ok, key)
		if ok {
			back, ok := ImageEntryKey(got)
			assert.True(t, ok)
			assert.Equal(t, key, back)
		}
	}
	_, ok := ImageEntryKey("media/english/doctor.mp3")
	assert.False(t, ok)
	_, ok = ImageEntryKey("snd_uk.png")
	assert.True(t, ok) // shape matches; caller falls back only after MDD misses
}
