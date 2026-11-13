package decoder

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"unicode/utf16"

	"github.com/ChaosNyaruko/ondict/util"

	"github.com/stretchr/testify/require"
)

func TestDecodeString_UTF8(t *testing.T) {
	m := &MDict{encoding: "UTF-8"}
	result := m.decodeString([]byte("hello"))
	require.Equal(t, "hello", result)
}

func TestDecodeString_UTF16(t *testing.T) {
	m := &MDict{encoding: "UTF-16"}
	// Encode "hi" as little-endian UTF-16.
	b := []byte{'h', 0, 'i', 0}
	result := m.decodeString(b)
	require.Equal(t, "hi", result)
}

func TestDecodeString_DefaultEncoding(t *testing.T) {
	m := &MDict{}
	result := m.decodeString([]byte("world"))
	require.Equal(t, "world", result)
}

func TestDecode_InvalidExtension(t *testing.T) {
	m := &MDict{}
	// .txt is not a valid extension.
	err := m.Decode("/tmp/test.txt", false)
	require.Error(t, err)
	require.Contains(t, err.Error(), "unexpected file ext")
}

func singleResourceMDD(name string, data []byte) *MDict {
	var key []byte
	for _, r := range utf16.Encode([]rune(name)) {
		key = binary.LittleEndian.AppendUint16(key, r)
	}
	return &MDict{
		t:          ".mdd",
		encoding:   "UTF-16",
		numEntries: 1,
		keys:       []keyOffset{{key: key}},
		records:    data,
	}
}

func TestDumpDataRejectsEscapingPaths(t *testing.T) {
	for _, tc := range []struct {
		name     string
		resource string
		link     string
	}{
		{name: "parent traversal", resource: `\..\victim`},
		{name: "directory symlink", resource: `\escape\victim`, link: "escape"},
		{name: "file symlink", resource: `\victim`, link: "victim"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			cache := filepath.Join(dir, "cache")
			require.NoError(t, os.Mkdir(cache, 0o755))
			util.SetPaths(filepath.Join(dir, "config"), cache)
			t.Cleanup(func() { util.SetPaths("", "") })

			victim := filepath.Join(dir, "victim")
			original := []byte("original content")
			require.NoError(t, os.WriteFile(victim, original, 0o600))
			if tc.link != "" {
				target := victim
				if tc.link == "escape" {
					target = dir
				}
				if err := os.Symlink(target, filepath.Join(cache, tc.link)); err != nil {
					t.Skipf("symlinks unavailable: %v", err)
				}
			}

			m := singleResourceMDD(tc.resource, []byte("replacement"))
			err := m.DumpData()
			got, readErr := os.ReadFile(victim)
			require.NoError(t, readErr)
			require.Equal(t, original, got, "extraction must not modify files outside the cache")
			require.Error(t, err)
		})
	}
}

func TestDumpDataExtractsNestedResource(t *testing.T) {
	dir := t.TempDir()
	cache := filepath.Join(dir, "cache")
	util.SetPaths(filepath.Join(dir, "config"), cache)
	t.Cleanup(func() { util.SetPaths("", "") })

	data := []byte{0, 1, 2, 0xff}
	m := singleResourceMDD(`\images\示例.png`, data)
	require.NoError(t, m.DumpData())
	got, err := os.ReadFile(filepath.Join(cache, "images", "示例.png"))
	require.NoError(t, err)
	require.Equal(t, data, got)
}
