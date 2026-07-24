package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestParsePublicBaseURLRequiresAnOrigin(t *testing.T) {
	for _, raw := range []string{
		"https://recipes.example.com/path",
		"https://user@recipes.example.com",
		"https://recipes.example.com?query=1",
		"https://recipes.example.com#fragment",
		"//recipes.example.com",
		"https://exa%mple.com",
		"ftp://recipes.example.com",
		"http://recipes.example.com",
		"https://:443",
		"https://recipes.example.com:",
	} {
		t.Run(raw, func(t *testing.T) {
			if _, err := parsePublicBaseURL(raw); err == nil {
				t.Fatalf("parsePublicBaseURL(%q) error = nil, want rejection", raw)
			}
		})
	}
}

func TestParsePublicBaseURLAcceptsHTTPSAndLocalHTTPOrigins(t *testing.T) {
	for raw, want := range map[string]string{
		" https://recipes.example.com/ ": "https://recipes.example.com",
		"http://localhost:8080":          "http://localhost:8080",
		"http://127.0.0.1:8080/":         "http://127.0.0.1:8080",
		"http://[::1]:8080":              "http://[::1]:8080",
	} {
		got, err := parsePublicBaseURL(raw)
		if err != nil || got != want {
			t.Fatalf("parsePublicBaseURL(%q) = %q, %v; want %q", raw, got, err, want)
		}
	}
}

func TestWriteBackupExcludesTemporaryDirectoriesAndSymlinks(t *testing.T) {
	root := t.TempDir()
	id := "00000000-0000-4000-8000-000000000001"
	if err := os.MkdirAll(filepath.Join(root, id), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, id, "recipe.json"), []byte("recipe"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, ".update-"+id+"-123"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".update-"+id+"-123", "partial"), []byte("partial"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, id, "recipe.json"), filepath.Join(root, id, "linked.json")); err != nil {
		t.Fatal(err)
	}

	destination := filepath.Join(t.TempDir(), "backup.zip")
	if err := writeBackup(root, destination); err != nil {
		t.Fatalf("writeBackup() error = %v", err)
	}
	reader, err := zip.OpenReader(destination)
	if err != nil {
		t.Fatalf("open backup: %v", err)
	}
	defer reader.Close()
	if len(reader.File) != 1 || reader.File[0].Name != id+"/recipe.json" {
		t.Fatalf("backup files = %#v, want only recipe JSON", reader.File)
	}
	if err := writeBackup(root, destination); err == nil {
		t.Fatal("writeBackup() overwrote an existing archive")
	}
}

func TestWriteBackupRejectsSymlinkedDestinationParentInsideData(t *testing.T) {
	root := t.TempDir()
	backupDirectory := filepath.Join(root, "backups")
	if err := os.Mkdir(backupDirectory, 0o750); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	linkedParent := filepath.Join(outside, "linked-parent")
	if err := os.Symlink(backupDirectory, linkedParent); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(linkedParent, "backup.zip")

	if err := writeBackup(root, destination); err == nil {
		t.Fatal("writeBackup() accepted a destination whose symlinked parent resolves inside data")
	}
	if _, err := os.Stat(filepath.Join(backupDirectory, "backup.zip")); !os.IsNotExist(err) {
		t.Fatalf("backup inside data error = %v, want not found", err)
	}
}
