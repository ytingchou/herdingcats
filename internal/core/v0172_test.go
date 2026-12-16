package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// v0.17.2: Windows scripts must be ASCII-only. Windows PowerShell 5.1
// reads a BOM-less .ps1 as ANSI, so non-ASCII text garbles and can break
// quotes/braces ("missing closing }"); cmd.exe parses .bat in the console
// codepage with the same failure mode. ASCII parses identically in every
// encoding. .ps1 files additionally keep a UTF-8 BOM as belt-and-braces;
// .bat must NOT have one (BOM breaks the first @echo off line in cmd).
func TestWindowsScriptsASCIIOnly(t *testing.T) {
	root := filepath.Join("..", "..")
	var scripts []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if info.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".ps1" || ext == ".bat" || ext == ".cmd" {
			scripts = append(scripts, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(scripts) == 0 {
		t.Fatal("no Windows scripts found; walk root wrong?")
	}
	for _, path := range scripts {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		rel, _ := filepath.Rel(root, path)
		hasBOM := len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF
		body := b
		if hasBOM {
			body = b[3:]
		}
		for i, c := range body {
			if c > 127 {
				t.Errorf("%s: non-ASCII byte 0x%02X at offset %d; Windows scripts must be ASCII-only (PowerShell 5.1 ANSI fallback garbles text and breaks parsing)", rel, c, i)
				break
			}
		}
		switch strings.ToLower(filepath.Ext(path)) {
		case ".ps1":
			if !hasBOM {
				t.Errorf("%s: missing UTF-8 BOM (keep it even though content is ASCII-only)", rel)
			}
		case ".bat", ".cmd":
			if hasBOM {
				t.Errorf("%s: must not have a UTF-8 BOM (breaks @echo off in cmd.exe)", rel)
			}
		}
	}
	// The desktop shortcut keeps its Chinese name via code points, so the
	// ASCII-only rule does not change what users see on the desktop.
	ps1, err := os.ReadFile(filepath.Join(root, "install.ps1"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(ps1), "0x8C93") {
		t.Error("install.ps1 lost the code-point-built Chinese shortcut name")
	}
}
