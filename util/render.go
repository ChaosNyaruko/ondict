package util

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// imageEntryKey matches MDX headwords that hold an embedded illustration
// rather than a definition, e.g. LDOCE5++ "ldoce4188jpg": the extension is
// glued to the name without a dot.
var imageEntryKey = regexp.MustCompile(`^[A-Za-z0-9_-]+?(jpg|jpeg|png|gif)$`)

// ImageEntryFilename maps an image entry key to the resource filename it is
// served under: "ldoce4188jpg" → "ldoce4188.jpg".
func ImageEntryFilename(key string) (string, bool) {
	m := imageEntryKey.FindStringSubmatch(key)
	if m == nil || len(key) == len(m[1]) {
		return "", false
	}
	return key[:len(key)-len(m[1])] + "." + m[1], true
}

// ImageEntryKey is the inverse of ImageEntryFilename:
// "ldoce4188.jpg" → "ldoce4188jpg".
func ImageEntryKey(filename string) (string, bool) {
	dot := strings.LastIndexByte(filename, '.')
	if dot <= 0 {
		return "", false
	}
	key := filename[:dot] + filename[dot+1:]
	if f, ok := ImageEntryFilename(key); !ok || f != filename {
		return "", false
	}
	return key, true
}

func ReplaceLINK(raw string) string {
	if link, ok := strings.CutPrefix(raw, "@@@LINK="); ok && string(link)[len(link)-1] == 0 {
		link = link[:len(link)-3] // ending with \r\n\x00
		if filename, ok := ImageEntryFilename(link); ok {
			// The target only holds a hidden base64 image, so show the image
			// itself instead of a link to an empty page. data-img-src opens
			// the full-size view in the lightbox in dict.html.
			src := "/" + url.PathEscape(filename)
			return fmt.Sprintf(`<div class="mdx-link-image"><img src="%s" data-img-src="%s" alt="%s" style="max-width:100%%;max-height:240px;cursor:zoom-in"></div>`,
				src, src, link)
		}
		raw = fmt.Sprintf(`<div>See <a class="Crossrefto" href="/dict?query=%s&engine=mdx&format=html">%s</a> for more</div>`,
			url.QueryEscape(link), link)
	}
	return raw
}
