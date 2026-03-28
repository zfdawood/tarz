package cmd

import (
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"tarz/internal/archive"
	"tarz/internal/ui"
)

// GzipCmd returns the gzip subcommand group.
func GzipCmd() *cobra.Command {
	g := &cobra.Command{
		Use:   "gzip",
		Short: "Compress or decompress gzip (.gz) files",
		Long:  `Standalone gzip operations: compress files to .gz, decompress .gz files, or test integrity.`,
	}
	g.AddCommand(gzipCompressCmd(), gzipDecompressCmd(), gzipTestCmd())
	return g
}

func gzipCompressCmd() *cobra.Command {
	var (
		output string
		level  int
		keep   bool
	)

	c := &cobra.Command{
		Use:   "compress <file>...",
		Short: "Compress file(s) with gzip",
		Long: `Compress one or more files using gzip.

Examples:
  tarz gzip compress data.csv
  tarz gzip compress data.csv -o data.csv.gz --level 9
  tarz gzip compress large.bin --keep`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, src := range args {
				dest := output
				if dest == "" {
					dest = src + ".gz"
				}

				stat, err := os.Stat(src)
				if err != nil {
					ui.PrintError("Cannot stat %s: %v", src, err)
					continue
				}

				ui.PrintInfo("Compressing %s -> %s (level %d)", src, dest, level)
				pb := ui.NewProgressBar(stat.Size(), "Compressing")

				err = archive.GzipCompress(src, dest, level, func(n int64) { pb.Set64(n) })
				if err != nil {
					pb.Clear()
					ui.PrintError("Failed: %v", err)
					continue
				}

				outStat, _ := os.Stat(dest)
				if outStat != nil {
					ratio := float64(outStat.Size()) / float64(stat.Size()) * 100
					ui.PrintSuccess("%s -> %s (%.1f%% of original)",
						ui.HumanSize(stat.Size()), ui.HumanSize(outStat.Size()), ratio)
				}

				if !keep {
					os.Remove(src)
				}
			}
			return nil
		},
	}

	c.Flags().StringVarP(&output, "output", "o", "", "output file (single input only)")
	c.Flags().IntVarP(&level, "level", "l", gzip.DefaultCompression, "compression level 1-9 (-1=default)")
	c.Flags().BoolVarP(&keep, "keep", "k", false, "keep original file")
	return c
}

func gzipDecompressCmd() *cobra.Command {
	var (
		output string
		keep   bool
	)

	c := &cobra.Command{
		Use:     "decompress <file.gz>...",
		Short:   "Decompress .gz file(s)",
		Aliases: []string{"d", "inflate", "gunzip"},
		Long: `Decompress one or more gzip-compressed files.

Examples:
  tarz gzip decompress data.csv.gz
  tarz gzip decompress archive.gz -o ./output/
  tarz gzip decompress file.gz --keep`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, src := range args {
				if !strings.HasSuffix(strings.ToLower(src), ".gz") {
					ui.PrintWarn("Skipping %s -- not a .gz file", src)
					continue
				}

				dest := output
				if dest == "" {
					dest = strings.TrimSuffix(src, ".gz")
					if _, err := os.Stat(dest); err == nil {
						ext := filepath.Ext(dest)
						base := strings.TrimSuffix(dest, ext)
						dest = base + "_extracted" + ext
					}
				}

				ui.PrintInfo("Decompressing %s -> %s", src, dest)
				pb := ui.NewProgressBar(-1, "Decompressing")

				err := archive.GzipDecompress(src, dest, func(n int64) { pb.Set64(n) })
				if err != nil {
					pb.Clear()
					ui.PrintError("Failed: %v", err)
					continue
				}

				if outStat, err := os.Stat(dest); err == nil {
					ui.PrintSuccess("Written: %s (%s)", dest, ui.HumanSize(outStat.Size()))
				}

				if !keep {
					os.Remove(src)
				}
			}
			return nil
		},
	}

	c.Flags().StringVarP(&output, "output", "o", "", "output path (file or directory)")
	c.Flags().BoolVarP(&keep, "keep", "k", false, "keep the original .gz file")
	return c
}

func gzipTestCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "test <file.gz>...",
		Short: "Verify integrity of .gz file(s)",
		Long:  `Read through each .gz file to confirm it decompresses without error.`,
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			allOK := true
			for _, src := range args {
				f, err := os.Open(src)
				if err != nil {
					ui.PrintError("%s: cannot open: %v", src, err)
					allOK = false
					continue
				}

				gr, err := gzip.NewReader(f)
				if err != nil {
					f.Close()
					ui.PrintError("%s: INVALID -- %v", src, err)
					allOK = false
					continue
				}

				_, err = io.Copy(io.Discard, gr)
				gr.Close()
				f.Close()

				if err != nil {
					ui.PrintError("%s: CORRUPT -- %v", src, err)
					allOK = false
				} else {
					ui.PrintSuccess("%s: OK", src)
				}
			}
			if !allOK {
				os.Exit(1)
			}
			return nil
		},
	}
}
