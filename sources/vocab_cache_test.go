package sources

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/ChaosNyaruko/ondict/render"
	"github.com/ChaosNyaruko/ondict/util"
	"github.com/stretchr/testify/require"
)

func setupCacheEnvironment(t *testing.T) string {
	t.Helper()
	configDir, cacheDir := t.TempDir(), t.TempDir()
	util.SetPaths(configDir, cacheDir)
	original := G
	G = &Dicts{}
	once = sync.Once{}
	t.Cleanup(func() { G = original; once = sync.Once{}; util.SetPaths("", "") })
	return configDir
}

func TestLoadIgnoresCacheForDisabledDictionaries(t *testing.T) {
	configDir := setupCacheEnvironment(t)
	require.NoError(t, os.WriteFile(filepath.Join(configDir, "config.json"), []byte(`{"dicts":[{"name":"disabled","type":"LONGMAN/Easy","enabled":false}]}`), 0o600))
	db, err := sql.Open("sqlite3", "file:"+util.VocabDB())
	require.NoError(t, err)
	require.NoError(t, resetVocabTable(db))
	_, err = db.Exec(`INSERT INTO vocab(word,src,def) VALUES('doctor','disabled.mdx','stale-disabled-definition')`)
	require.NoError(t, err)
	require.NoError(t, setDumpStatus(db, "done"))
	require.NoError(t, db.Close())

	require.NoError(t, G.Load(true, false, true))
	require.Empty(t, QueryMDX("doctor", "raw"), "disabled dictionary must not remain queryable through an old cache")
	require.Empty(t, Complete("doc", CompletionPrefix, 10))
}

func writeCacheConfig(t *testing.T, c Config) {
	t.Helper()
	data, err := json.Marshal(c)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(util.ConfigPath(), "config.json"), data, 0o600))
}

func seedVocabCache(t *testing.T, inputs vocabCacheInputs) {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+util.VocabDB())
	require.NoError(t, err)
	defer db.Close()
	require.NoError(t, resetVocabTable(db))
	for i, source := range inputs.Sources {
		_, err := db.Exec(`INSERT INTO vocab(word,src,def) VALUES('doctor',?,?)`,
			source.Path, fmt.Sprintf(`<a href="sound://%d.mp3">definition-%d</a>`, i, i))
		require.NoError(t, err)
	}
	require.NoError(t, BuildDefinitionSearchIndex(db, inputs.Tokenizer))
	require.NoError(t, setDumpStatus(db, "done"))
	_, err = db.Exec(`INSERT INTO search_meta(key,value) VALUES(?,?)`, vocabCacheInputsKey, inputs.fingerprint())
	require.NoError(t, err)
}

func cacheFixture(t *testing.T) (Config, vocabCacheInputs) {
	t.Helper()
	setupCacheEnvironment(t)
	c := DefaultConfig()
	c.Dicts = []DictConfig{{Name: "first", Type: "LONGMAN5/Online"}, {Name: "second", Type: "LONGMAN/Easy"}}
	writeCacheConfig(t, c)
	require.NoError(t, os.MkdirAll(util.DictsPath(), 0o700))
	for _, path := range configuredMDXPaths(c) {
		require.NoError(t, os.WriteFile(path, []byte("source-content"), 0o600))
	}
	inputs, err := newVocabCacheInputs(c, configuredMDXPaths(c), 0, c.Search.DefinitionIndex.Tokenizer)
	require.NoError(t, err)
	seedVocabCache(t, inputs)
	return c, inputs
}

func TestVocabCacheInvalidation(t *testing.T) {
	for _, name := range []string{"unchanged", "added", "disabled", "removed", "reordered", "type", "tokenizer", "same size and timestamp replacement", "missing source", "JSON override", "legacy", "partial export"} {
		t.Run(name, func(t *testing.T) {
			c, inputs := cacheFixture(t)
			require.True(t, isVocabCacheCurrent(util.VocabDB(), inputs))
			switch name {
			case "added":
				c.Dicts = append(c.Dicts, DictConfig{Name: "third", Type: "LONGMAN/Easy"})
				require.NoError(t, os.WriteFile(filepath.Join(util.DictsPath(), "third.mdx"), []byte("third source"), 0o600))
			case "disabled":
				disabled := false
				c.Dicts[0].Enabled = &disabled
			case "removed":
				c.Dicts = c.Dicts[1:]
			case "reordered":
				c.Dicts[0], c.Dicts[1] = c.Dicts[1], c.Dicts[0]
			case "type":
				c.Dicts[0].Type = "OLD9"
			case "tokenizer":
				c.Search.DefinitionIndex.Tokenizer = DefinitionTokenizerTrigram
			case "same size and timestamp replacement":
				path := inputs.Sources[0].Path
				before, err := os.Stat(path)
				require.NoError(t, err)
				require.NoError(t, os.WriteFile(path, []byte("SOURCE-content"), 0o600))
				require.NoError(t, os.Chtimes(path, before.ModTime(), before.ModTime()))
			case "missing source":
				require.NoError(t, os.Remove(inputs.Sources[0].Path))
			case "JSON override":
				require.NoError(t, os.WriteFile(filepath.Join(util.DictsPath(), "first.json"), []byte(`{"doctor":"fresh"}`), 0o600))
			case "legacy", "partial export":
				db, err := sql.Open("sqlite3", "file:"+util.VocabDB())
				require.NoError(t, err)
				if name == "legacy" {
					_, err = db.Exec(`DELETE FROM search_meta WHERE key=?`, vocabCacheInputsKey)
				} else {
					inputs.Limit = 10
					_, err = db.Exec(`UPDATE search_meta SET value=? WHERE key=?`, inputs.fingerprint(), vocabCacheInputsKey)
				}
				require.NoError(t, err)
				require.NoError(t, db.Close())
			}
			current, err := newVocabCacheInputs(c, configuredMDXPaths(c), 0, c.Search.DefinitionIndex.Tokenizer)
			if name == "missing source" || name == "JSON override" {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.Equal(t, name == "unchanged", isVocabCacheCurrent(util.VocabDB(), current))
			}
		})
	}
}

func TestLoadCurrentCachePreservesDictionaryOrderAndType(t *testing.T) {
	cacheFixture(t)
	require.NoError(t, G.Load(true, false, true))
	result := QueryMDX("doctor", "raw")
	require.Equal(t, 1, strings.Count(result, "definition-0"))
	require.Equal(t, 1, strings.Count(result, "definition-1"))
	require.Less(t, strings.Index(result, "definition-0"), strings.Index(result, "definition-1"))
	require.Len(t, *G, 2)
	require.Equal(t, render.Longman5Online, (*G)[0].Type)
	require.Equal(t, render.LongmanEasy, (*G)[1].Type)
	// Both are local MDX content, so audio plays in place regardless of Type.
	require.Contains(t, result, `data-audio-src="/0.mp3"`)
	require.Contains(t, result, `data-audio-src="/1.mp3"`)
	require.NotContains(t, result, `href="/0.mp3"`)
	require.Equal(t, []string{"doctor"}, Complete("doc", CompletionPrefix, 10))
}

func TestLoadJSONOverrideRejectsMDXCache(t *testing.T) {
	c, _ := cacheFixture(t)
	// Both sources must have JSON overrides to avoid falling back to our fingerprint-only MDX fixtures.
	for _, d := range c.Dicts {
		require.NoError(t, os.WriteFile(filepath.Join(util.DictsPath(), d.Name+".json"), []byte(`{"doctor":"fresh-json-definition"}`), 0o600))
	}
	require.NoError(t, G.Load(true, false, true))
	result := QueryMDX("doctor", "raw")
	require.Contains(t, result, "fresh-json-definition")
	require.NotContains(t, result, "definition-0")
	require.Error(t, DefinitionSearchReady(), "obsolete FTS rows must not remain available")
}

func TestCacheBuildRejectsChangedInputsWithoutReplacingPublishedCache(t *testing.T) {
	c, _ := cacheFixture(t)
	mdxPath := "../testdata/Longman Dictionary of Contemporary English.mdx"
	inputs, err := newVocabCacheInputs(c, []string{mdxPath}, 10, c.Search.DefinitionIndex.Tokenizer)
	require.NoError(t, err)
	c.Dicts[0].Type = "OLD9"
	writeCacheConfig(t, c)
	require.Error(t, dumpVocabCache(util.VocabDB(), inputs))
	rows := (&DBIExact{}).GetRawOutputs("doctor")
	require.Len(t, rows, 2)
	require.Contains(t, rows[0].GetDefinition(), "definition-0")
	require.True(t, IsDumpComplete(util.VocabDB()))
}
