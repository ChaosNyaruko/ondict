package sources

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/ChaosNyaruko/ondict/util"
)

const vocabCacheInputsKey = "vocab_cache_inputs"

type vocabCacheSource struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type vocabCacheInputs struct {
	Version   int                `json:"version"`
	Config    Config             `json:"config"`
	Sources   []vocabCacheSource `json:"sources"`
	Limit     int                `json:"limit"`
	Tokenizer string             `json:"tokenizer"`
}

func configuredMDXPaths(c Config) []string {
	var paths []string
	for _, d := range c.Dicts {
		if d.Enabled == nil || *d.Enabled {
			paths = append(paths, filepath.Join(util.DictsPath(), d.Name+".mdx"))
		}
	}
	return paths
}

func newVocabCacheInputs(c Config, paths []string, limit int, tokenizer string) (vocabCacheInputs, error) {
	c.Search.DefinitionIndex.Tokenizer = normalizeDefinitionTokenizer(c.Search.DefinitionIndex.Tokenizer)
	c.Dicts = append([]DictConfig(nil), c.Dicts...)
	for i := range c.Dicts {
		enabled := c.Dicts[i].Enabled == nil || *c.Dicts[i].Enabled
		c.Dicts[i].Enabled = &enabled
	}
	inputs := vocabCacheInputs{Version: 1, Config: c, Limit: limit, Tokenizer: normalizeDefinitionTokenizer(tokenizer)}
	for _, path := range paths {
		path, err := filepath.Abs(path)
		if err != nil {
			return inputs, err
		}
		// The MDX exporter cannot represent the JSON override used by loadDecodedMdx.
		jsonPath := strings.TrimSuffix(path, filepath.Ext(path)) + ".json"
		if _, err := os.Stat(jsonPath); err == nil {
			return inputs, fmt.Errorf("JSON dictionary override is not cacheable: %s", jsonPath)
		} else if !os.IsNotExist(err) {
			return inputs, err
		}
		file, err := os.Open(path)
		if err != nil {
			return inputs, err
		}
		hash := sha256.New()
		_, readErr := io.Copy(hash, file)
		closeErr := file.Close()
		if readErr != nil {
			return inputs, readErr
		}
		if closeErr != nil {
			return inputs, closeErr
		}
		inputs.Sources = append(inputs.Sources, vocabCacheSource{Path: path, SHA256: hex.EncodeToString(hash.Sum(nil))})
	}
	return inputs, nil
}

func (inputs vocabCacheInputs) fingerprint() string {
	// Only JSON-serializable scalar fields, structs and slices are present.
	data, _ := json.Marshal(inputs)
	return string(data)
}

func isVocabCacheCurrent(dbPath string, inputs vocabCacheInputs) bool {
	if len(inputs.Sources) == 0 {
		return false
	}
	db, err := sql.Open("sqlite3", "file:"+dbPath+"?mode=ro")
	if err != nil {
		return false
	}
	defer db.Close()
	var fingerprint string
	err = db.QueryRow(`SELECT value FROM search_meta WHERE key = ?
  AND EXISTS (SELECT 1 FROM search_meta WHERE key = ? AND value = 'done')`,
		vocabCacheInputsKey, dumpStatusKey).Scan(&fingerprint)
	return err == nil && fingerprint == inputs.fingerprint()
}

func (inputs vocabCacheInputs) stillCurrent() error {
	c, err := ReadConfig()
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	paths := make([]string, len(inputs.Sources))
	for i, source := range inputs.Sources {
		paths[i] = source.Path
	}
	current, err := newVocabCacheInputs(c, paths, inputs.Limit, inputs.Tokenizer)
	if err != nil {
		return err
	}
	if current.fingerprint() != inputs.fingerprint() {
		return fmt.Errorf("dictionary inputs changed during cache build")
	}
	return nil
}
