package rcd

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestFindServiceScriptFilesystem(t *testing.T) {
	for _, scenario := range []string{"priority", "directory fallback", "symlink", "dangling symlink fallback", "directory only", "missing"} {
		t.Run(scenario, func(t *testing.T) {
			root := t.TempDir()
			first := filepath.Join(root, "local")
			second := filepath.Join(root, "system")
			for _, dir := range []string{first, second} {
				if err := os.Mkdir(dir, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			firstScript := filepath.Join(first, "sshd")
			secondScript := filepath.Join(second, "sshd")
			writeScript := func(path string) {
				t.Helper()
				if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			want := ""
			switch scenario {
			case "priority":
				writeScript(firstScript)
				writeScript(secondScript)
				want = firstScript
			case "directory fallback", "directory only":
				if err := os.Mkdir(firstScript, 0o755); err != nil {
					t.Fatal(err)
				}
				if scenario == "directory fallback" {
					writeScript(secondScript)
					want = secondScript
				}
			case "symlink":
				writeScript(secondScript)
				// Relative links are resolved from the script's directory.
				if err := os.Symlink(filepath.Join("..", "system", "sshd"), firstScript); err != nil {
					t.Fatal(err)
				}
				want = firstScript
			case "dangling symlink fallback":
				if err := os.Symlink("missing-target", firstScript); err != nil {
					t.Fatal(err)
				}
				writeScript(secondScript)
				want = secondScript
			}

			got, err := findServiceScript("sshd", []string{first, second}, os.Stat)
			if want == "" {
				if !errors.Is(err, ErrServiceNotFound) {
					t.Fatalf("error = %v, want ErrServiceNotFound", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Fatalf("path = %q, want %q", got, want)
			}
		})
	}
}
