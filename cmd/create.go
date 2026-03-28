package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"tarz/internal/archive"
	"tarz/internal/ui"
)

func CreateCmd() *cobra.Command {
	var (
		compress    bool
		verbose     bool
		dereference bool
		excludes    []string
		showProgress bool
	)

	c := &cobra.Command{
		Use:   "create <archive> <source>...",
		Short: "Create a tar archive from files or directories",
		Long: `Create a new tar archive from one or more files or directories.

Examples:
  tarz create backup.tar ./mydir
  tarz create backup.tar.gz -z ./mydir ./config.json
  tarz create archive.tar ./src --exclude "*.log" --exclude ".git"
  tarz create snapshot.tgz -z --dereference ./project`,
		Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			dest := args[0]
			sources := args[1:]

			// Auto-detect compression from extension
			if !cmd.Flags().Changed("compress") {
				lower := strings.ToLower(dest)
				if strings.HasSuffix(lower, ".tar.gz") || strings.HasSuffix(lower, ".tgz") {
					compress = true
				}
			}

			ui.PrintInfo("Creating archive: %s", dest)
			for _, s := range sources {
				ui.PrintInfo("  adding: %s", s)
			}
			if compress {
				ui.PrintInfo("  compression: gzip")
			}
			fmt.Println()

			var bar interface{ Add(int) error }
			opts := archive.CreateOptions{
				Compress:    compress,
				Verbose:     verbose,
				Dereference: dereference,
				Excludes:    excludes,
			}

			if showProgress && !verbose {
				pb := ui.NewProgressBar(-1, "Archiving")
				bar = pb
				opts.Progress = func(path string, n int64) {
					pb.Add(int(n))
				}
			}
			_ = bar

			if err := archive.Create(dest, sources, opts); err != nil {
				ui.PrintError("Failed: %v", err)
				os.Exit(1)
			}

			stat, _ := os.Stat(dest)
			size := int64(0)
			if stat != nil {
				size = stat.Size()
			}
			ui.PrintSuccess("Archive created: %s (%s)", dest, ui.HumanSize(size))
			return nil
		},
	}

	c.Flags().BoolVarP(&compress, "compress", "z", false, "gzip-compress the archive")
	c.Flags().BoolVarP(&verbose, "verbose", "v", false, "print each file as it is added")
	c.Flags().BoolVar(&dereference, "dereference", false, "follow symbolic links")
	c.Flags().StringArrayVar(&excludes, "exclude", nil, "exclude files matching pattern (repeatable)")
	c.Flags().BoolVar(&showProgress, "progress", true, "show progress bar")

	return c
}
