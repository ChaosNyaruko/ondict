package sources

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
)

type fakeSearcher map[string]string

func (f fakeSearcher) GetRawOutputs(word string) []RawOutput {
	if def, ok := f[word]; ok {
		return []RawOutput{output{rawWord: word, def: def}}
	}
	return nil
}

func TestImageEntryFile(t *testing.T) {
	img := []byte("\xff\xd8\xff\xe0fake-jpeg")
	enc := base64.StdEncoding.EncodeToString(img)
	old := *G
	t.Cleanup(func() { *G = old })
	*G = Dicts{{searcher: fakeSearcher{
		"ldoce4188jpg": `<span id="ldoce4188jpg" style="display:none" base64="data:image/jpeg;base64,` + enc[:8] + "\r\n" + enc[8:] + `"></span>`,
		"plainjpg":     `<b>not an image</b>`,
	}}}

	assert.Equal(t, img, GetMDDFile("ldoce4188.jpg"))
	assert.Nil(t, GetMDDFile("plain.jpg"), "entry without embedded image")
	assert.Nil(t, GetMDDFile("missing.jpg"), "no such entry")
	assert.Nil(t, GetMDDFile("doctor.mp3"), "not an image name")
}
