package pgdump

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	repeatablePrefix = "R__"
	repeatableSuffix = ".sql"
)

// isRepeatableMigration reports whether name is a root-level repeatable
// migration (R__description.sql). The check is case-sensitive and requires the
// exact .sql suffix, matching orcacommon's rule.
func isRepeatableMigration(name string) bool {
	return strings.HasPrefix(name, repeatablePrefix) && strings.HasSuffix(name, repeatableSuffix)
}

// stageVersionedMigrations returns a migration directory that holds only the
// versioned *.sql files from src and a freshly generated atlas.sum. Repeatable
// migrations carry seed data, so a schema-only dump must not execute them.
//
// When src has no repeatable files, src itself is returned with a no-op
// cleanup. Otherwise the staged copy lives in a temporary directory and the
// returned cleanup removes it.
func stageVersionedMigrations(src string) (staged string, skipped int, cleanup func(), err error) {
	entries, err := os.ReadDir(src)
	if err != nil {
		return "", 0, nil, fmt.Errorf("read migration directory: %w", err)
	}

	var versioned []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, repeatableSuffix) {
			continue
		}
		if isRepeatableMigration(name) {
			skipped++
			continue
		}
		versioned = append(versioned, name)
	}
	if skipped == 0 {
		return src, 0, func() {}, nil
	}

	tmp, err := os.MkdirTemp("", "schemachecker-versioned-*")
	if err != nil {
		return "", 0, nil, fmt.Errorf("create staged migration directory: %w", err)
	}

	for _, name := range versioned {
		data, err := os.ReadFile(filepath.Join(src, name))
		if err != nil {
			os.RemoveAll(tmp)
			return "", 0, nil, fmt.Errorf("read migration file %s: %w", name, err)
		}
		if err := os.WriteFile(filepath.Join(tmp, name), data, 0o644); err != nil {
			os.RemoveAll(tmp)
			return "", 0, nil, fmt.Errorf("stage migration file %s: %w", name, err)
		}
	}

	// The staged directory must stay a valid Atlas migration directory even
	// when the source atlas.sum is stale or absent.
	if err := WriteAtlasSum(tmp); err != nil {
		os.RemoveAll(tmp)
		return "", 0, nil, fmt.Errorf("write atlas checksum: %w", err)
	}

	return tmp, skipped, func() { os.RemoveAll(tmp) }, nil
}
