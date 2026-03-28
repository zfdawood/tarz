package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"tarz/internal/archive"
	"tarz/internal/ui"
)

func AppendCmd() *cobra.Command {
	var verbose bool

	c := &cobra.Command{
		Use:   "append <archive.tar> <source>...",
		Short: "Append files to an existing (uncompressed) tar archive",
		Long: `Append one or more files or directories to an existing tar archive.

Note: This only works with uncompressed .tar archives. Gzip-compressed
archives (.tar.gz, .tgz) cannot be appended to directly — extract,
modify, and re-create them instead.

Examples:
  tarz append archive.tar newfile.txt
  tarz append archive.tar ./newdir ./extra.conf`,
		Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			archivePath := args[0]
			sources := args[1:]

			if _, err := os.Stat(archivePath); os.IsNotExist(err) {
				ui.PrintError("Archive not found: %s", archivePath)
				os.Exit(1)
			}

			ui.PrintInfo("Appending to: %s", archivePath)
			for _, s := range sources {
				ui.PrintInfo("  +%s", s)
			}
			fmt.Println()

			opts := archive.CreateOptions{
				Compress: false,
				Verbose:  verbose,
			}

			if err := archive.Append(archivePath, sources, opts); err != nil {
				ui.PrintError("Append failed: %v", err)
				os.Exit(1)
			}

			ui.PrintSuccess("Appended %d source(s) to %s", len(sources), archivePath)
			return nil
		},
	}

	c.Flags().BoolVarP(&verbose, "verbose", "v", false, "print each file as it is added")
	return c
}
