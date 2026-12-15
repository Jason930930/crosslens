// Package source loads Gno packages from disk or from a live chain.
package source

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// GeneratedTest is the file name CrossLens writes its tests to.
const GeneratedTest = "generated_audit_test.gno"

// Package is a Gno package: its path and its files by name.
type Package struct {
	Path  string
	Dir   string // "" when loaded from a chain
	Files map[string]string
}

var moduleRE = regexp.MustCompile(`(?m)^\s*module\s*=\s*"([^"]+)"`)

// IsRemote reports whether target names an on-chain package rather than a directory.
func IsRemote(target string) bool {
	return strings.HasPrefix(target, "gno.land/")
}

// Load reads target from rpc if it is a package path, from disk otherwise.
func Load(target, rpc string) (*Package, error) {
	if IsRemote(target) {
		return loadRemote(strings.TrimSuffix(target, "/"), rpc)
	}
	return loadDir(target)
}

func loadDir(dir string) (*Package, error) {
	mod, err := os.ReadFile(filepath.Join(dir, "gnomod.toml"))
	if err != nil {
		return nil, fmt.Errorf("%s is not a Gno package: %w", dir, err)
	}
	m := moduleRE.FindSubmatch(mod)
	if m == nil {
		return nil, fmt.Errorf("%s: gnomod.toml has no module path", dir)
	}
	p := &Package{Path: string(m[1]), Dir: dir, Files: map[string]string{"gnomod.toml": string(mod)}}
	names, err := filepath.Glob(filepath.Join(dir, "*.gno"))
	if err != nil {
		return nil, err
	}
	for _, name := range names {
		b, err := os.ReadFile(name)
		if err != nil {
			return nil, err
		}
		p.Files[filepath.Base(name)] = string(b)
	}
	return p, p.check()
}

func loadRemote(path, rpc string) (*Package, error) {
	list, err := Query(rpc, "vm/qfile", path)
	if err != nil {
		return nil, err
	}
	p := &Package{Path: path, Files: map[string]string{}}
	for _, name := range strings.Fields(list) {
		if !strings.HasSuffix(name, ".gno") && name != "gnomod.toml" {
			continue
		}
		// Names come from the chain and may be written to disk later.
		if name != filepath.Base(name) {
			return nil, fmt.Errorf("%s: unexpected file name %q", path, name)
		}
		if p.Files[name], err = Query(rpc, "vm/qfile", path+"/"+name); err != nil {
			return nil, err
		}
	}
	return p, p.check()
}

func (p *Package) check() error {
	if len(p.SourceNames()) == 0 {
		return fmt.Errorf("%s has no .gno source files", p.Path)
	}
	return nil
}

// IsTest reports whether a file holds tests, which are not part of the contract.
func IsTest(name string) bool {
	return strings.HasSuffix(name, "_test.gno") || strings.HasSuffix(name, "_filetest.gno")
}

// SourceNames lists the contract's own files, sorted.
func (p *Package) SourceNames() []string {
	var names []string
	for name := range p.Files {
		if strings.HasSuffix(name, ".gno") && !IsTest(name) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// Hash identifies the contract's source. Tests and gnomod.toml are left out:
// the chain rewrites gnomod.toml, and tests do not change behaviour.
func (p *Package) Hash() string {
	h := sha256.New()
	for _, name := range p.SourceNames() {
		fmt.Fprintf(h, "%s\x00%d\x00%s", name, len(p.Files[name]), p.Files[name])
	}
	return hex.EncodeToString(h.Sum(nil))
}

// WriteTo writes the package's files into dir.
func (p *Package) WriteTo(dir string) error {
	for name, body := range p.Files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			return err
		}
	}
	return nil
}

var client = &http.Client{Timeout: 30 * time.Second}

// Query runs an ABCI query against a Gno.land RPC endpoint.
func Query(rpc, path, data string) (string, error) {
	req, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "abci_query",
		"params": map[string]any{
			"path": path, "data": base64.StdEncoding.EncodeToString([]byte(data)),
			"height": "0", "prove": false,
		},
	})
	if err != nil {
		return "", err
	}
	resp, err := client.Post(httpURL(rpc), "application/json", bytes.NewReader(req))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return "", err
	}
	return decodeQuery(body, path, data)
}

func decodeQuery(body []byte, path, data string) (string, error) {
	var out struct {
		Error *struct {
			Message string `json:"message"`
			Data    string `json:"data"`
		} `json:"error"`
		Result struct {
			Response struct {
				ResponseBase struct {
					Error json.RawMessage
					Data  string
					Log   string
				}
			} `json:"response"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return "", fmt.Errorf("unexpected RPC answer: %w", err)
	}
	if out.Error != nil {
		return "", errors.New(strings.TrimSpace(out.Error.Message + " " + out.Error.Data))
	}
	base := out.Result.Response.ResponseBase
	if len(base.Error) > 0 && string(base.Error) != "null" {
		reason := strings.TrimSpace(base.Log)
		if i := strings.IndexByte(reason, '\n'); i > 0 {
			reason = reason[:i]
		}
		return "", fmt.Errorf("%s %s: %s %s", path, data, base.Error, reason)
	}
	b, err := base64.StdEncoding.DecodeString(base.Data)
	return string(b), err
}

// httpURL accepts the endpoint spellings gnokey does.
func httpURL(rpc string) string {
	if rest, ok := strings.CutPrefix(rpc, "tcp://"); ok {
		return "http://" + rest
	}
	if !strings.Contains(rpc, "://") {
		return "http://" + rpc
	}
	return rpc
}
