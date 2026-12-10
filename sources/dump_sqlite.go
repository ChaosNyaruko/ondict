package sources

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ChaosNyaruko/ondict/decoder"
	_ "github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
	"github.com/schollz/progressbar/v3"
	log "github.com/sirupsen/logrus"
)

const dumpStatusKey = "dump_status"

// IsDumpComplete checks completion only; cache reuse also requires matching inputs.
func IsDumpComplete(dbPath string) bool {
	db, err := sql.Open("sqlite3", "file:"+dbPath+"?mode=ro")
	if err != nil {
		return false
	}
	defer db.Close()
	var val string
	err = db.QueryRow(`SELECT value FROM search_meta WHERE key = ?`, dumpStatusKey).Scan(&val)
	return err == nil && val == "done"
}

func DumpMDXFilesToSQLite(dbPath string, mdxPaths []string, limit int, tokenizer string) error {
	c, err := ReadConfig()
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	inputs, err := newVocabCacheInputs(c, mdxPaths, limit, tokenizer)
	if err != nil {
		return err
	}
	return dumpVocabCache(dbPath, inputs)
}

func dumpVocabCache(dbPath string, inputs vocabCacheInputs) error {
	file, err := os.CreateTemp(filepath.Dir(dbPath), ".vocab-*.db")
	if err != nil {
		return err
	}
	tempPath := file.Name()
	defer os.Remove(tempPath)
	if err := file.Close(); err != nil {
		return err
	}
	db, err := sql.Open("sqlite3", "file:"+tempPath)
	if err != nil {
		return fmt.Errorf("open db err: %v", err)
	}
	defer db.Close()

	if err := setDumpStatus(db, "in_progress"); err != nil {
		return err
	}
	if err := resetVocabTable(db); err != nil {
		return err
	}
	for _, source := range inputs.Sources {
		if err := dumpSingleMDXToSQLite(db, source.Path, inputs.Limit); err != nil {
			return err
		}
	}
	if err := ensureVocabIndex(db); err != nil {
		return err
	}
	if err := BuildDefinitionSearchIndex(db, inputs.Tokenizer); err != nil {
		return fmt.Errorf("build definition search index: %v", err)
	}
	if err := inputs.stillCurrent(); err != nil {
		return err
	}
	if _, err := db.Exec(`INSERT INTO search_meta(key, value) VALUES(?, ?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`,
		vocabCacheInputsKey, inputs.fingerprint()); err != nil {
		return err
	}
	if err := setDumpStatus(db, "done"); err != nil {
		return err
	}
	if err := db.Close(); err != nil {
		return err
	}
	// Readers see either the previous complete cache or the new complete cache.
	return os.Rename(tempPath, dbPath)
}

// vocabWordIndex lets headword lookups (word = ?, optionally AND src = ?) and
// prefix completion (word LIKE 'x%', NOCASE column) use an index instead of
// scanning every row of every dictionary.
const vocabWordIndex = "i_vocab_word_src"

func ensureVocabIndex(db *sql.DB) error {
	if _, err := db.Exec(`CREATE INDEX IF NOT EXISTS ` + vocabWordIndex + ` ON vocab(word, src)`); err != nil {
		return fmt.Errorf("create vocab word index: %w", err)
	}
	return nil
}

// ensureVocabIndexAt adds the word index to an existing cache built before
// the index existed, so it does not have to be rebuilt from the MDX files.
func ensureVocabIndexAt(dbPath string) error {
	db, err := sql.Open("sqlite3", "file:"+dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	return ensureVocabIndex(db)
}

func setDumpStatus(db *sql.DB, status string) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS search_meta(
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL
	)`)
	if err != nil {
		return fmt.Errorf("ensure search_meta: %w", err)
	}
	_, err = db.Exec(`INSERT INTO search_meta(key, value) VALUES(?, ?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`, dumpStatusKey, status)
	return err
}

func resetVocabTable(db *sql.DB) error {
	_, err := db.Exec(`DROP TABLE IF EXISTS vocab;
CREATE TABLE IF NOT EXISTS vocab(
    word TEXT NOT NULL COLLATE NOCASE,
    src TEXT NOT NULL DEFAULT "",
    def TEXT NOT NULL DEFAULT "",
    def_text TEXT NOT NULL DEFAULT ""
)`)
	if err != nil {
		return fmt.Errorf("create table error: %v", err)
	}
	return nil
}

func dumpSingleMDXToSQLite(db *sql.DB, mdxPath string, limit int) error {
	m := &decoder.MDict{}
	err := m.Decode(mdxPath, false)
	if err != nil {
		return fmt.Errorf("failed to decode mdx file[%v], err: %v", mdxPath, err)
	}
	defer m.Close()

	log.Infof("Decoding dict %q......", mdxPath)
	words, err := m.DumpDict(limit)
	if err != nil {
		return fmt.Errorf("DumpDict %v err: %v", mdxPath, err)
	}

	log.Infof("Inserting dict to database %q.....", mdxPath)
	bar := progressbar.Default(int64(len(words)), fmt.Sprintf("Inserting dict to database: %v", mdxPath))

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare("INSERT INTO vocab (word, src, def, def_text) VALUES (?, ?, ?, ?)")
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer stmt.Close()

	for k, vs := range words {
		for _, v := range vs {
			if _, err := stmt.Exec(k, mdxPath, v, extractVisibleText(v)); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("insert word %q: %w", k, err)
			}
		}
		_ = bar.Add(1)
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	log.Infof("Dump %q success!", mdxPath)
	return nil
}
