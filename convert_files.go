package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/electrikmilk/cherri/internal/language/convert"
	"github.com/electrikmilk/cherri/internal/language/edition"
	"github.com/electrikmilk/cherri/internal/language/migrate"
	"github.com/electrikmilk/cherri/internal/language/schema"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

type location struct {
	file string
	line int
}

type conversionSnapshot struct {
	previous *sourceBundle
	origins  map[string][]location
	id       edition.ID
	files    map[string][]byte
	root     string
}

func newSnapshot(id edition.ID) *conversionSnapshot {
	return &conversionSnapshot{id: id, origins: map[string][]location{}, files: map[string][]byte{}}
}

func (s *conversionSnapshot) readSource(path string) (string, error) {
	if s.root == "" {
		s.root = filepath.Dir(path)
	}
	if _, seen := s.files[path]; seen || len(s.files) >= 256 {
		return "", fmt.Errorf("cyclic or repeated dependency %s", path)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	s.files[path] = b
	text := string(b)
	classic := s.id == edition.Legacy || s.id == edition.Original
	if classic {
		cursor := 1
		var lines []location
		add := func(end int) {
			for ; cursor < end; cursor++ {
				lines = append(lines, location{path, cursor})
			}
		}
		expanded, e := migrate.ExpandForOne(text, func(name string, line int) (string, error) {
			dir := filepath.Dir(path)
			if s.id == edition.Legacy {
				dir = s.root
			}
			p := filepath.Join(dir, name)
			if filepath.IsAbs(name) {
				p = name
			}
			v, e := s.readSource(p)
			if e != nil {
				return "", convert.Problem{Line: line, Reason: e.Error()}
			}
			add(line)
			lines = append(lines, s.origins[p]...)
			cursor++
			return v, nil
		})
		if e != nil {
			return "", e
		}
		add(strings.Count(text, "\n") + 2)
		s.origins[path] = lines
		text = expanded
	}
	if strings.Contains(text, "import") || strings.Contains(text, "embedFile") {
		lexer := syntax.NewLexer(source.NewFile("convert", path, 1, text))
		for tok := lexer.NextToken(); tok.Type != syntax.TokenEOF; tok = lexer.NextToken() {
			if (classic || tok.Type != syntax.TokenImport) && !(tok.Type == syntax.TokenIdent && tok.Text == "embedFile") {
				continue
			}
			val := lexer.NextToken()
			if val.Type == syntax.TokenLParen {
				val = lexer.NextToken()
			}
			if val.Type != syntax.TokenString && val.Type != syntax.TokenRawString {
				return "", convert.Problem{Line: tok.Span.Start.Line, Reason: "dependency needs a static path"}
			}
			p := filepath.Join(filepath.Dir(path), val.Text)
			if !filepath.IsLocal(val.Text) {
				return "", convert.Problem{Line: tok.Span.Start.Line, Reason: "dependency outside source directory"}
			}
			if _, ok := s.files[p]; ok {
				continue
			}
			if tok.Type == syntax.TokenImport {
				_, err = s.readSource(p)
			} else {
				s.files[p], err = os.ReadFile(p)
			}
			if err != nil {
				return "", convert.Problem{Line: tok.Span.Start.Line, Reason: err.Error()}
			}
		}
	}
	return text, nil
}

func (s *conversionSnapshot) locate(path string, err error) error {
	p, ok := err.(convert.Problem)
	if !ok || p.Line <= 0 || p.Line > len(s.origins[path]) {
		return err
	}
	at := s.origins[path][p.Line-1]
	p.Line = at.line
	if at.file != path {
		p.Reason = fmt.Sprintf("%s:%d: %s", at.file, at.line, p.Reason)
	}
	return p
}

func (s *conversionSnapshot) verify() error {
	for path, original := range s.files {
		current, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(original, current) {
			return fmt.Errorf("source dependency changed during conversion: %s", path)
		}
	}
	return nil
}

// The only public entry point is an exclusive hard link to a fully staged
// file. A collision never truncates a sibling, even via a dangling symlink.
func (s *conversionSnapshot) publish(target string, r *conversion) error {
	dir, err := os.MkdirTemp(filepath.Dir(target), ".convert-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	temp := filepath.Join(dir, "one.cherri")
	if err = os.WriteFile(temp, []byte(r.Preview), 0600); err != nil {
		return err
	}
	if r.Archive {
		record, e := s.bundle(r)
		if e != nil {
			return e
		}
		bundle := filepath.Join(dir, "sources.json")
		if e = os.WriteFile(bundle, record, 0600); e != nil {
			return e
		}
		if e = os.Link(bundle, target+".sources.json"); e != nil {
			return e
		}
		defer func() {
			if err != nil {
				if a, e := os.Lstat(bundle); e == nil {
					if b, e := os.Lstat(target + ".sources.json"); e == nil && os.SameFile(a, b) {
						os.Remove(target + ".sources.json")
					}
				}
			}
		}()
	}
	if err = s.verify(); err != nil {
		return err
	}
	err = os.Link(temp, target)
	return err
}

type sourceBundle struct {
	Version  int               `json:"version"`
	Edition  edition.ID        `json:"edition"`
	Profile  string            `json:"profile"`
	Catalog  string            `json:"catalog"`
	Triggers string            `json:"triggers"`
	Compiler string            `json:"compilerSHA256"`
	Target   string            `json:"target"`
	Workflow string            `json:"oneSHA256"`
	Files    map[string][]byte `json:"sources"`
	Hashes   map[string]string `json:"sha256"`
}

func conversionDigest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func (s *conversionSnapshot) bundle(r *conversion) ([]byte, error) {
	// Re-export the original inputs, not a wrapper around the last archive.
	if s.previous != nil {
		record := *s.previous
		record.Workflow = conversionDigest([]byte(r.Preview))
		return json.Marshal(record)
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	if r.Edition == edition.Original {
		exe = filepath.Join(filepath.Dir(exe), "cherri-3.0")
	}
	binary, err := os.Open(exe)
	if err != nil {
		return nil, err
	}
	defer binary.Close()
	hash := sha256.New()
	if _, err = io.Copy(hash, binary); err != nil {
		return nil, err
	}
	record := sourceBundle{Version: 1, Edition: r.Edition, Profile: "unsigned release", Catalog: schema.DefaultRegistry().Fingerprint(), Triggers: schema.NativeTriggerFingerprint(), Target: schema.Versions["27"], Compiler: fmt.Sprintf("%x", hash.Sum(nil)), Workflow: conversionDigest([]byte(r.Preview)), Files: s.files, Hashes: map[string]string{}}
	for p, b := range s.files {
		record.Hashes[p] = conversionDigest(b)
	}
	return json.Marshal(record)
}

func (s *conversionSnapshot) verifyBundle(path string) error {
	data, err := os.ReadFile(path + ".sources.json")
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var b sourceBundle
	if err = json.Unmarshal(data, &b); err != nil {
		return err
	}
	if b.Version != 1 || len(b.Files) == 0 || len(b.Files) != len(b.Hashes) || b.Workflow != conversionDigest(s.files[path]) || b.Catalog != schema.DefaultRegistry().Fingerprint() || b.Triggers != schema.NativeTriggerFingerprint() || b.Target != schema.Versions["27"] {
		return fmt.Errorf("stale conversion bundle")
	}
	if _, err := edition.ID("").With(b.Edition); err != nil || len(b.Compiler) != sha256.Size*2 || b.Profile != "unsigned release" {
		return fmt.Errorf("invalid archive compiler record")
	}
	for p, data := range b.Files {
		if b.Hashes[p] != conversionDigest(data) {
			return fmt.Errorf("conversion dependency hash mismatch for %s", p)
		}
	}
	s.files[path+".sources.json"] = data
	s.previous = &b
	return nil
}
