package source

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHashCoversOnlyTheContract(t *testing.T) {
	base := map[string]string{"a.gno": "package a", "b.gno": "package a // b", "gnomod.toml": "x", "a_test.gno": "t"}
	hash := func(change func(map[string]string)) string {
		files := map[string]string{}
		for k, v := range base {
			files[k] = v
		}
		change(files)
		return (&Package{Files: files}).Hash()
	}
	want := hash(func(map[string]string) {})
	if len(want) != 64 {
		t.Fatalf("hash %q", want)
	}
	if hash(func(f map[string]string) { f["a_test.gno"] = "other"; f["gnomod.toml"] = "y"; f["z_filetest.gno"] = "" }) != want {
		t.Error("tests and gnomod.toml must not change the hash")
	}
	for name, change := range map[string]func(map[string]string){
		"edit":         func(f map[string]string) { f["a.gno"] += " " },
		"rename":       func(f map[string]string) { f["c.gno"] = f["b.gno"]; delete(f, "b.gno") },
		"move content": func(f map[string]string) { f["a.gno"], f["b.gno"] = f["b.gno"], f["a.gno"] },
	} {
		if hash(change) == want {
			t.Errorf("%s must change the hash", name)
		}
	}
}

func TestLoadDir(t *testing.T) {
	dir := t.TempDir()
	if _, err := Load(dir, ""); err == nil {
		t.Error("a directory without gnomod.toml is not a package")
	}
	os.WriteFile(filepath.Join(dir, "gnomod.toml"), []byte("module = \"gno.land/r/a/b\"\ngno = \"0.9\"\n"), 0o644)
	if _, err := Load(dir, ""); err == nil {
		t.Error("a package without sources is refused")
	}
	os.WriteFile(filepath.Join(dir, "b.gno"), []byte("package b"), 0o644)
	p, err := Load(dir, "")
	if err != nil || p.Path != "gno.land/r/a/b" || len(p.SourceNames()) != 1 {
		t.Errorf("%+v %v", p, err)
	}
}

func TestDecodeQuery(t *testing.T) {
	ok := `{"result":{"response":{"ResponseBase":{"Error":null,"Data":"` + base64.StdEncoding.EncodeToString([]byte("hi")) + `"}}}}`
	if got, err := decodeQuery([]byte(ok), "p", "d"); got != "hi" || err != nil {
		t.Errorf("%q %v", got, err)
	}
	for _, body := range []string{
		`{"result":{"response":{"ResponseBase":{"Error":{"@type":"/vm.InvalidPkgPathError"},"Data":null,"Log":"no such package\nstack"}}}}`,
		`{"error":{"code":-32603,"message":"Internal error","data":"boom"}}`,
		`<html>`,
	} {
		if _, err := decodeQuery([]byte(body), "p", "d"); err == nil || strings.Contains(err.Error(), "stack") {
			t.Errorf("%s: err %v", body, err)
		}
	}
}
