package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/visdomtech/schemachecker-go/internal/checkererror"
	"github.com/visdomtech/schemachecker-go/internal/pgdump"
)

// RunHash executes the hash subcommand.
// Usage: hash [migrations]
//
// Writes the directory's atlas.sum in Atlas's checksum format, replacing any
// existing file. It is the equivalent of `atlas migrate hash --dir`.
func RunHash(args []string) error {
	if len(args) != 2 {
		return UsageError("Invalid command line arguments.\nUsage hash [migrations]")
	}

	migrations := args[1]
	if err := pgdump.WriteAtlasSum(migrations); err != nil {
		return checkererror.Wrap(checkererror.ExitInfra, err, "write atlas checksum: %s", err)
	}

	fmt.Printf("Wrote %s\n", filepath.Join(migrations, "atlas.sum"))
	return nil
}
