package decoder

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"hash/adler32"
	"io"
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

func TestReadAtIndexLazyBlockSpans(t *testing.T) {
	blocks := [][]byte{
		[]byte("prefix"),
		[]byte("abcdefgh"),
		[]byte("ijklmnopq"),
		[]byte("rstuv"),
		{0, 1, 2, 0xff},
		[]byte("suffix"),
	}
	var compressed bytes.Buffer
	var sizes []recordBlock
	for _, block := range blocks {
		var payload bytes.Buffer
		w := zlib.NewWriter(&payload)
		_, err := w.Write(block)
		require.NoError(t, err)
		require.NoError(t, w.Close())
		compressed.Write([]byte{2, 0, 0, 0})
		require.NoError(t, binary.Write(&compressed, binary.BigEndian, adler32.Checksum(block)))
		compressed.Write(payload.Bytes())
		sizes = append(sizes, recordBlock{
			CompSize: uint64(8 + payload.Len()), DecompSize: uint64(len(block)),
		})
	}
	all := bytes.Join(blocks, nil)
	for _, tc := range []struct {
		name       string
		start, end int
		last       bool
	}{
		{name: "three blocks", start: 8, end: 27},
		{name: "last entry spans remaining blocks", start: 8, end: len(all), last: true},
		{name: "within one block", start: 8, end: 12},
		{name: "two blocks", start: 12, end: 17},
		{name: "ends on block boundary", start: 8, end: 23},
		{name: "whole block", start: 6, end: 14},
		{name: "last entry within last block", start: len(all) - 3, end: len(all), last: true},
		{name: "empty entry", start: 14, end: 14},
		{name: "empty entry at EOF", start: len(all), end: len(all), last: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			keys := []keyOffset{{offset: 0}, {offset: uint64(tc.start)}}
			if !tc.last {
				keys = append(keys, keyOffset{offset: uint64(tc.end)})
			}
			// Include a prefix to exercise the absolute file offset as well as
			// compressed block offsets, which differ from decoded byte offsets.
			const prefix = "fixture-header"
			var fixture bytes.Buffer
			fixture.WriteString(prefix)
			require.NoError(t, binary.Write(&fixture, binary.BigEndian, recordSection{
				NumBlocks: uint64(len(sizes)), NumEntries: uint64(len(keys)),
				IndexLen: uint64(len(sizes) * 16), BlocksLen: uint64(compressed.Len()),
			}))
			require.NoError(t, binary.Write(&fixture, binary.BigEndian, sizes))
			fixture.Write(compressed.Bytes())
			path := filepath.Join(t.TempDir(), "records")
			require.NoError(t, os.WriteFile(path, fixture.Bytes(), 0o600))

			for _, lazy := range []bool{false, true} {
				file, err := os.Open(path)
				require.NoError(t, err)
				t.Cleanup(func() { require.NoError(t, file.Close()) })
				_, err = file.Seek(int64(len(prefix)), io.SeekStart)
				require.NoError(t, err)
				m := &MDict{
					file: file, keys: keys, numEntries: len(keys),
					lazy: lazy, lazyOffset: len(prefix),
				}
				require.NoError(t, m.decodeRecordSection(file, lazy))
				require.Equal(t, all[tc.start:tc.end], m.ReadAtIndex(1), "lazy=%v", lazy)
			}
		})
	}
}
