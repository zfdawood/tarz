package main

import (
	"fmt"
	"os"

	"tarz/cmd"

	"github.com/spf13/cobra"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "tarz",
		Short: "Interactive tarball and gzip utility",
		Long: `tarz — a comprehensive CLI for creating, extracting, inspecting,
and manipulating tar archives and gzip-compressed files.

Core commands:
  tarz create archive.tar.gz ./mydir        Create an archive
  tarz extract archive.tar.gz -o ./output  Extract an archive
  tarz list archive.tar.gz -l              List contents
  tarz info archive.tar.gz                 Show archive stats
  tarz append archive.tar newfile.txt      Append to archive
  tarz diff v1.tar.gz v2.tar.gz           Compare two archives
  tarz cat archive.tar.gz README.md        Print one file to stdout
  tarz extract-files archive.tar.gz a b    Extract specific files

Gzip:
  tarz gzip compress file.txt             Compress to .gz
  tarz gzip decompress file.txt.gz        Decompress .gz
  tarz gzip test file.gz                  Verify integrity

Streaming (pipe-friendly):
  tarz stream pack ./dir | ssh h "cat > b.tar.gz"
  cat archive.tar.gz | tarz stream unpack -o ./dest

Split / Join large archives:
  tarz split huge.tar.gz --size 100MB
  tarz join huge.part01 -o huge.tar.gz

Automation:
  tarz watch ./src -o backups/src -z --max-keep 10

Configuration:
  tarz config show
  tarz config set compression_level 9
  tarz config edit

Interactive guided mode:
  tarz interactive`,
		Version: "2.0.0",
	}

	rootCmd.AddCommand(
		// Core archive ops
		cmd.CreateCmd(),
		cmd.ExtractCmd(),
		cmd.ListCmd(),
		cmd.InfoCmd(),
		cmd.AppendCmd(),
		cmd.DiffCmd(),
		cmd.CatCmd(),
		cmd.ExtractFilesCmd(),

		// Gzip group
		cmd.GzipCmd(),

		// Streaming
		cmd.StreamCmd(),

		// Split / join
		cmd.SplitCmd(),
		cmd.JoinCmd(),

		// Watch / auto-backup
		cmd.WatchCmd(),

		// Config management
		cmd.ConfigCmd(),

		// Guided TUI
		cmd.InteractiveCmd(),
	)

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
