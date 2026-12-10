package sources

import (
	"strings"

	log "github.com/sirupsen/logrus"

	"github.com/ChaosNyaruko/ondict/util"
)

// IExact is a case in-sensitive search source, no other fuzzy searching algos.
type DBIExact struct {
	source string
}

var _ Searcher = &DBIExact{}

func NewDBIExact() Searcher {
	return &DBIExact{}
}

func (e *DBIExact) GetRawOutputs(input string) []RawOutput {
	db, err := openVocabDB()
	if err != nil {
		log.Errorf("open db err: %v", err)
		return nil
	}
	defer db.Close()
	res := make([]RawOutput, 0, 1)

	// NOTE: we don't very care about the security problem here.
	// And based on this doc https://go.dev/doc/database/sql-injection, there will not be sql injection problem.
	rows, err := db.Query("SELECT word, src, def FROM vocab WHERE word = ? AND (? = '' OR src = ?)", input, e.source, e.source)
	if err != nil {
		log.Errorf("select from vocab error: %v", err)
		return nil
	}
	defer rows.Close()
	for rows.Next() {
		var ro output
		if err := rows.Scan(&ro.rawWord, &ro.src, &ro.def); err != nil {
			log.Errorf("scan row for %q err: %v", input, err)
			return res
		}
		ro.def = util.ReplaceLINK(ro.def)
		res = append(res, ro)
	}
	return res
}

type DBDict struct {
	source string
}

func (d *DBDict) Keys() []string {
	// basically called by fzf filter
	db, err := openVocabDB()
	if err != nil {
		log.Errorf("open db err: %v", err)
		return nil
	}
	defer db.Close()

	// NOTE: we don't very care about the security problem here.
	// And based on this doc https://go.dev/doc/database/sql-injection, there will not be sql injection problem.
	rows, err := db.Query("SELECT word FROM vocab WHERE ? = '' OR src = ?", d.source, d.source)
	if err != nil {
		log.Errorf("select from vocab error: %v", err)
		return nil
	}
	defer rows.Close()
	var res []string
	for rows.Next() {
		var ro output
		if err := rows.Scan(&ro.rawWord); err != nil {
			log.Errorf("scan row for err: %v", err)
			return res
		}
		res = append(res, ro.rawWord)
	}
	return res
}

func (d *DBDict) Get(s string) string {
	panic("We don't call DBDict.Get directly, use searcher instead")
}

func (d *DBDict) WordsWithPrefix(prefix string) []string {
	// TODO: very slow if the db is large.
	db, err := openVocabDB()
	if err != nil {
		log.Errorf("open db err: %v", err)
		return nil
	}
	defer db.Close()

	pattern := prefix + "%"

	// NOTE: we don't very care about the security problem here.
	// And based on this doc https://go.dev/doc/database/sql-injection, there will not be sql injection problem.
	rows, err := db.Query("SELECT word FROM vocab WHERE word LIKE ? AND (? = '' OR src = ?) ORDER BY word", pattern, d.source, d.source)
	if err != nil {
		log.Errorf("select %q from vocab error: %v", prefix, err)
		return nil
	}
	defer rows.Close()
	var res []string
	seen := make(map[string]struct{})
	for rows.Next() {
		var ro output
		if err := rows.Scan(&ro.rawWord); err != nil {
			log.Errorf("scan row for %q err: %v", prefix, err)
			return res
		}
		lword := strings.ToLower(ro.rawWord)
		if _, ok := seen[lword]; ok {
			continue
		}
		seen[lword] = struct{}{}
		res = append(res, ro.rawWord)
	}
	return res
}
