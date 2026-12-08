package pgdump

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestStageVersionedMigrations(t *testing.T) {
	tests := []struct {
		name        string
		files       map[string]string
		dirs        []string
		wantSkipped int
		wantStaged  bool
		wantSQL     []string
	}{
		{
			name: "mixed directory",
			files: map[string]string{
				"20261203153000_baseline.sql": "CREATE TABLE baseline (id int);",
				"R__01_a.sql":                 "INSERT INTO seed VALUES (1);",
				"R__02_b.sql":                 "INSERT INTO seed VALUES (2);",
				"atlas.sum":                   "stale",
			},
			dirs:        []string{"nested"},
			wantSkipped: 2,
			wantStaged:  true,
			wantSQL:     []string{"20261203153000_baseline.sql"},
		},
		{
			name: "no repeatables",
			files: map[string]string{
				"V1.0.0__a.sql": "CREATE TABLE a (id int);",
				"atlas.sum":     "stale",
			},
			wantSkipped: 0,
			wantStaged:  false,
			wantSQL:     []string{"V1.0.0__a.sql"},
		},
		{
			name: "lowercase r prefix is versioned",
			files: map[string]string{
				"r__lowercase.sql": "CREATE TABLE lower (id int);",
				"R__seed.sql":      "INSERT INTO seed VALUES (1);",
				"atlas.sum":        "stale",
			},
			wantSkipped: 1,
			wantStaged:  true,
			wantSQL:     []string{"r__lowercase.sql"},
		},
		{
			name: "non sql repeatable is ignored",
			files: map[string]string{
				"R__seed.sql": "INSERT INTO seed VALUES (1);",
				"R__note.txt": "not a migration",
				"atlas.sum":   "stale",
			},
			wantSkipped: 1,
			wantStaged:  true,
			wantSQL:     nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := t.TempDir()
			for name, content := range tt.files {
				if err := os.WriteFile(filepath.Join(src, name), []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			for _, dir := range tt.dirs {
				if err := os.MkdirAll(filepath.Join(src, dir), 0o755); err != nil {
					t.Fatal(err)
				}
			}

			staged, skipped, cleanup, err := stageVersionedMigrations(src)
			if err != nil {
				t.Fatal(err)
			}
			if skipped != tt.wantSkipped {
				t.Errorf("skipped = %d, want %d", skipped, tt.wantSkipped)
			}
			if !tt.wantStaged && staged != src {
				t.Errorf("staged = %q, want the source directory %q", staged, src)
			}
			if tt.wantStaged && staged == src {
				t.Errorf("staged = source directory, want a temporary copy")
			}

			if got := sqlFiles(t, staged); !equalStrings(got, tt.wantSQL) {
				t.Errorf("staged sql files = %v, want %v", got, tt.wantSQL)
			}

			if tt.wantStaged {
				sum := readFile(t, filepath.Join(staged, "atlas.sum"))
				if strings.Contains(sum, "stale") {
					t.Error("staged atlas.sum is the stale source checksum, want a regenerated one")
				}
				if lines := strings.Split(strings.TrimRight(sum, "\n"), "\n"); len(lines) != 1+len(tt.wantSQL) {
					t.Errorf("staged atlas.sum has %d lines, want %d: %q", len(lines), 1+len(tt.wantSQL), sum)
				}
			}

			cleanup()

			if tt.wantStaged {
				if _, err := os.Stat(staged); !os.IsNotExist(err) {
					t.Errorf("cleanup did not remove staged directory %q", staged)
				}
			}
			for name, content := range tt.files {
				if got := readFile(t, filepath.Join(src, name)); got != content {
					t.Errorf("source file %q was modified: got %q, want %q", name, got, content)
				}
			}
		})
	}
}

func sqlFiles(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func equalStrings(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
