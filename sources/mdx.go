package sources

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/ChaosNyaruko/ondict/decoder"
	"github.com/ChaosNyaruko/ondict/render"
	"github.com/ChaosNyaruko/ondict/util"
)

var Gbold = "**"
var Gitalic = "*"

// allCss holds the concatenation of every *.css file found in DictsPath(),
// loaded once during G.Load(). Injected as a single <style> block per entry.
var allCss string

// OnMDDDumped is an optional callback invoked after MDD resources are
// successfully extracted. Set this before calling G.Load() to write a
// marker file on mobile so the dump is skipped on subsequent launches.
var OnMDDDumped func()

// mddFiles holds loaded MDD decoders for on-demand file extraction.
// Populated during G.Load() when mdd=false (lazy/mobile mode).
var mddFiles []*decoder.MDict
var mddMu sync.Mutex

// GetMDDFile looks up a resource file (e.g. "GB_hello0205.mp3") across all
// loaded MDD dictionaries and returns its raw bytes. Returns nil if not found.
func GetMDDFile(name string) []byte {
	mddMu.Lock()
	for _, mdd := range mddFiles {
		if data := mdd.GetFile(name); data != nil {
			mddMu.Unlock()
			return data
		}
	}
	mddMu.Unlock()
	return imageEntryFile(name)
}

// embeddedImage matches the base64 data URI that image entries carry, e.g.
// LDOCE5++ "ldoce4188jpg": <span style="display:none" base64="data:image/jpeg;base64,...">.
var embeddedImage = regexp.MustCompile(`base64="data:image/[a-z+]+;base64,([A-Za-z0-9+/=\s]+)"`)

// imageEntryFile serves "ldoce4188.jpg" from the MDX entry "ldoce4188jpg"
// when no MDD holds such a file. Some dictionaries store illustrations as
// hidden entries instead of MDD resources.
func imageEntryFile(name string) []byte {
	key, ok := util.ImageEntryKey(name)
	if !ok {
		return nil
	}
	for _, dict := range *G {
		if dict.searcher == nil {
			continue
		}
		for _, ro := range dict.searcher.GetRawOutputs(key) {
			m := embeddedImage.FindStringSubmatch(ro.GetDefinition())
			if m == nil {
				continue
			}
			data, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(m[1]), ""))
			if err != nil {
				log.Warnf("decode embedded image %q: %v", key, err)
				continue
			}
			return data
		}
	}
	return nil
}

type Dicts []*MdxDict

var G = &Dicts{}
var once sync.Once

// initAllCss loads every *.css file present in DictsPath() and stores the
// concatenated result in allCss. Safe to call from both load paths.
func initAllCss() {
	css, err := loadAllCss()
	if err != nil {
		log.Warnf("loading css files: %v", err)
	}
	allCss = css
	if allCss != "" {
		log.Infof("loaded %d bytes of CSS from dicts/", len(allCss))
	}
}

func (g *Dicts) Load(fzf bool, mdd bool, lazy bool) error {
	once.Do(func() {
		t0 := time.Now()
		dbPath := util.VocabDB()
		c, err := ReadConfig()
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Fatalf("load config err: %v", err)
		}
		inputs, cacheErr := newVocabCacheInputs(c, configuredMDXPaths(c), 0, c.Search.DefinitionIndex.Tokenizer)
		loadConfig(c)

		// On mobile, vocab.db moved from files/ (ConfigPath) to cache/ (TmpDir).
		// Migrate it once so users don't have to re-dump after upgrading.
		if dbPath != filepath.Join(util.ConfigPath(), "vocab.db") {
			oldPath := filepath.Join(util.ConfigPath(), "vocab.db")
			if _, err := os.Stat(oldPath); err == nil && !isVocabCacheCurrent(dbPath, inputs) {
				log.Infof("migrating vocab.db from %s to %s", oldPath, dbPath)
				if err := os.Rename(oldPath, dbPath); err != nil {
					// Rename across filesystems (files/ → cache/) won't work — copy instead.
					if copyErr := copyFile(oldPath, dbPath); copyErr != nil {
						log.Warnf("vocab.db migration failed: %v", copyErr)
					} else {
						_ = os.Remove(oldPath)
						log.Infof("vocab.db migrated successfully")
					}
				} else {
					log.Infof("vocab.db migrated successfully")
				}
			}
		}

		// Completion alone is insufficient: the cache must describe these inputs.
		if cacheErr == nil && isVocabCacheCurrent(dbPath, inputs) {
			if err := ensureVocabIndexAt(dbPath); err != nil {
				log.Warnf("ensure vocab index: %v", err)
			}
			for _, d := range *g {
				if err := d.registerDictDB(); err != nil {
					log.Fatalf("register cached dictionary: %v", err)
				}
			}
			log.Infof("[timing] vocab.db loaded in %v — skipping MDX decode", time.Since(t0))
			initAllCss()
			loadMDDFiles()
			return
		}
		if _, err := os.Stat(dbPath); err == nil {
			// Remove obsolete derived data before serving requests, including FTS.
			log.Infof("vocab.db inputs changed or cache is incomplete; rebuilding")
			if err := os.Remove(dbPath); err != nil {
				log.Fatalf("remove obsolete vocab cache: %v", err)
			}
		}
		initAllCss()
		log.Infof("stuck at Register")
		for _, d := range *g {
			d.Register(fzf, mdd, lazy)
		}
		log.Infof("[timing] MDX Register took %v", time.Since(t0))

		// Only MDX-backed configurations can be exported by the cache writer.
		if cacheErr != nil {
			log.Infof("skipping vocab cache: %v", cacheErr)
			return
		}
		if len(inputs.Sources) == 0 {
			return
		}
		go func() {
			tDump := time.Now()
			if err := dumpVocabCache(dbPath, inputs); err != nil {
				log.Errorf("auto-dump: failed: %v", err)
				return
			}
			log.Infof("auto-dump: vocab.db ready in %v — next launch will use SQLite", time.Since(tDump))
		}()
	})
	log.Infof("stuck at Load")
	return nil
}

// loadMDDFiles reads config and lazily loads each .mdd file into mddFiles for
// on-demand audio/image serving. Called even on the SQLite fast-path so that
// MddFileHandler can serve resources without falling back to MDX decode.
func loadMDDFiles() {
	c, err := ReadConfig()
	if err != nil {
		log.Warnf("loadMDDFiles: could not read config: %v", err)
		return
	}
	for _, dc := range c.Dicts {
		if dc.Enabled != nil && !*dc.Enabled {
			continue
		}
		mddPath := filepath.Join(util.DictsPath(), dc.Name+".mdd")
		if _, err := os.Stat(mddPath); err != nil {
			continue // no .mdd for this dict
		}
		p := mddPath // capture for goroutine
		go func() {
			mdd := &decoder.MDict{}
			if err := mdd.Decode(p, true); err != nil {
				log.Errorf("lazy load %v err: %v", p, err)
				return
			}
			mddMu.Lock()
			mddFiles = append(mddFiles, mdd)
			mddMu.Unlock()
			log.Infof("lazy MDD loaded: %v", p)
		}()
	}
}

// copyFile copies src to dst, creating dst if it doesn't exist.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := out.ReadFrom(in); err != nil {
		_ = os.Remove(dst)
		return err
	}
	return out.Sync()
}

// AllCss returns the concatenated CSS for all loaded dictionaries.
// Used by the mobile direct-render path to inject styles without an HTTP round-trip.
func AllCss() string {
	return allCss
}

func QueryMDX(word string, f string) string {
	type mdxResult struct {
		raw RawOutput
		t   string // SourceType
	}
	var defs []mdxResult
	for _, dict := range *G {
		for _, ro := range dict.getBest(word) {
			defs = append(defs, mdxResult{ro, dict.Type})
		}
		log.Debugf("def of %q from %q", word, dict.MdxFile)
	}

	// TODO: put the render abstraction here?
	if f == "html" || f == "html_fragment" || f == "raw" {
		var style string
		if allCss != "" && f == "html" {
			style = fmt.Sprintf("<style>%s</style>", allCss)
		}
		var res []string
		for _, d := range defs {
			def := d.raw.GetDefinition()
			if def == "" {
				continue
			}
			h := render.HTMLRender{
				Raw:        def,
				SourceType: d.t,
				// LinkFormat ensures entry:// cross-ref links use the same
				// format as the current render (html vs html_fragment).
				LinkFormat: f,
				// EntryFetcher lets ShowImageHandler resolve big_pic cross-refs
				// at render time by fetching another entry's HTML server-side.
				EntryFetcher: func(w string) string { return QueryMDX(w, "html_fragment") },
			}
			rs := fmt.Sprintf("<div>%s%s</div> ", style, h.Render())
			res = append(res, rs)
		}
		return strings.Join(res, "<br><br>")
	}

	log.Debugf("query: %v, format: %v", word, f)
	var res string
	for _, d := range defs {
		def := d.raw.GetDefinition()
		if def == "" {
			continue
		}
		src := d.raw.GetSrc()
		ren := &render.MarkdownRender{
			Raw:        def,
			SourceType: d.t,
		}
		if strings.Contains(src, "LDOCE5") { // TODO: parse it better
			ren.SourceType = render.Longman5Online
		}
		log.Infof("source type: %v, %v, %v", src, d.t, ren.SourceType)
		res += "# " + d.raw.GetSrc() + "\n" + ren.Render() + "\n----\n"
	}
	return res
}

func loadDecodedMdx(filePath string, fzf bool, mdd bool, lazy bool) Dict {
	jsonData, err := os.ReadFile(filePath + ".json")
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatalf("Failed to read JSON file: %v, %v", filePath, err)
	} else if errors.Is(err, os.ErrNotExist) {
		log.Debugf("JSON file not exist: %v, fzf: %v, mdd: %v", filePath+".json", fzf, mdd)
		m := &decoder.MDict{}
		err := m.Decode(filePath+".mdx", fzf)
		if !lazy {
			go func() {
				m.DumpKeys()
			}()
		}
		if mdd {
			log.Infof("The server will dump mdd resources for [%v]!", filePath+".mdd")
			go func() {
				mdd := decoder.MDict{}
				if err := mdd.Decode(filePath+".mdd", false); err != nil {
					log.Errorf("parse %v.mdd err: %v", filePath, err)
				} else {
					log.Infof("[INFO] successfully decode %v.mdd", filePath)
					if err := mdd.DumpData(); err != nil {
						log.Errorf("dump mdd err: %v", err)
					} else if OnMDDDumped != nil {
						OnMDDDumped()
					}
				}
			}()
		} else {
			// Lazy mode: load MDD for on-demand file serving without dumping.
			mddPath := filePath + ".mdd"
			if _, err := os.Stat(mddPath); err == nil {
				go func() {
					mdd := &decoder.MDict{}
					if err := mdd.Decode(mddPath, true); err != nil {
						log.Errorf("lazy load %v.mdd err: %v", filePath, err)
						return
					}
					mddMu.Lock()
					mddFiles = append(mddFiles, mdd)
					mddMu.Unlock()
					log.Infof("lazy MDD loaded: %v", mddPath)
				}()
			}
		}
		if err != nil {
			log.Fatalf("Failed to load mdx file[%v], err: %v", filePath, err)
		}
		return m
	}

	// Define a map to hold the unmarshaled data
	data := Map(make(map[string]string))

	// Unmarshal the JSON data into the map
	err = json.Unmarshal(jsonData, &data)
	if err != nil {
		log.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	return data
}

type MdxDict struct {
	// SourceType
	Type string
	// For personal usage example, "oald9.json", or "Longman Dictionary of Contemporary English"
	MdxFile  string
	MdxDict  Dict // TODO: it's "embedded" in the searcher, maybe we can reduce mem usage when apply non-plain search algorithms.
	searcher Searcher
}

func (d *MdxDict) Get(word string) []string {
	results := d.searcher.GetRawOutputs(word)
	if len(results) == 0 {
		return []string{}
	}
	// TODO: Give user the options.
	// Naive solution: Give user the longest match.
	// What about same length? Show all of them.
	var maxes, defs []string
	for _, res := range results {
		m := res.GetMatch()
		if len(maxes) == 0 || len(m) > len(maxes[0]) {
			maxes = []string{m}
			defs = []string{res.GetDefinition()}
		} else if len(m) == len(maxes[0]) {
			maxes = append(maxes, m)
			defs = append(defs, res.GetDefinition())
		}
	}
	return defs
}

// getBest applies the same longest-match filtering as Get but returns the
// winning RawOutput values so callers retain src and other metadata.
func (d *MdxDict) getBest(word string) []RawOutput {
	results := d.searcher.GetRawOutputs(word)
	if len(results) == 0 {
		return nil
	}
	var best []RawOutput
	for _, res := range results {
		m := res.GetMatch()
		if len(best) == 0 || len(m) > len(best[0].GetMatch()) {
			best = []RawOutput{res}
		} else if len(m) == len(best[0].GetMatch()) {
			best = append(best, res)
		}
	}
	return best
}
