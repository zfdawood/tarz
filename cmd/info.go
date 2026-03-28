package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"tarz/internal/archive"
	"tarz/internal/ui"
)

func InfoCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "info <archive>",
		Short: "Display summary information about an archive",
		Long: `Show statistics and metadata about a tar or tar.gz archive.

Examples:
  tarz info archive.tar.gz
  tarz info backup.tar`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			src := args[0]

			if _, err := os.Stat(src); os.IsNotExist(err) {
				ui.PrintError("Archive not found: %s", src)
				os.Exit(1)
			}

			info, err := archive.Info(src)
			if err != nil {
				ui.PrintError("Failed to inspect archive: %v", err)
				os.Exit(1)
			}

			compression := "none (plain tar)"
			ratio := "N/A"
			if info.Compressed {
				compression = "gzip"
				if info.TotalSize > 0 {
					r := float64(info.CompressedSize) / float64(info.TotalSize) * 100
					ratio = fmt.Sprintf("%.1f%% of original", r)
				}
			}

			fmt.Println()
			ui.Header.Println("  Archive Information")
			ui.Separator()
			ui.PrintTable([][2]string{
				{"Path", info.Path},
				{"Compression", compression},
				{"Compressed size", ui.HumanSize(info.CompressedSize)},
				{"Uncompressed size", ui.HumanSize(info.TotalSize)},
				{"Compression ratio", ratio},
				{"Files", fmt.Sprintf("%d", info.FileCount)},
				{"Directories", fmt.Sprintf("%d", info.DirCount)},
				{"Symlinks", fmt.Sprintf("%d", info.SymlinkCount)},
				{"Total entries", fmt.Sprintf("%d", info.FileCount+info.DirCount+info.SymlinkCount)},
			})
			ui.Separator()
			fmt.Println()

			return nil
		},
	}

	return c
}
