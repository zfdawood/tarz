package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"tarz/internal/archive"
	"tarz/internal/ui"
)

func ExtractCmd() *cobra.Command {
	var (
		dest            string
		verbose         bool
		overwrite       bool
		stripComponents int
	)

	c := &cobra.Command{
		Use:   "extract <archive>",
		Short: "Extract files from a tar archive",
		Long: `Extract the contents of a tar or tar.gz archive.

Examples:
  tarz extract archive.tar.gz
  tarz extract archive.tar.gz -o ./output
  tarz extract archive.tar.gz --overwrite -v
  tarz extract archive.tar.gz --strip-components 1 -o ./dest`,
		Aliases: []string{"x", "unpack"},
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			src := args[0]

			if _, err := os.Stat(src); os.IsNotExist(err) {
				ui.PrintError("Archive not found: %s", src)
				os.Exit(1)
			}

			if dest == "" {
				dest = "."
			}

			ui.PrintInfo("Extracting: %s", src)
			ui.PrintInfo("  destination: %s", dest)
			if stripComponents > 0 {
				ui.PrintInfo("  strip components: %d", stripComponents)
			}
			fmt.Println()

			opts := archive.ExtractOptions{
				Dest:            dest,
				Verbose:         verbose,
				Overwrite:       overwrite,
				StripComponents: stripComponents,
			}

			pb := ui.NewProgressBar(-1, "Extracting")
			opts.Progress = func(path string, size int64) {
				pb.Add(int(size))
			}

			if err := archive.Extract(src, opts); err != nil {
				pb.Clear()
				ui.PrintError("Extraction failed: %v", err)
				os.Exit(1)
			}

			ui.PrintSuccess("Extracted to: %s", dest)
			return nil
		},
	}

	c.Flags().StringVarP(&dest, "output", "o", "", "output directory (default: current dir)")
	c.Flags().BoolVarP(&verbose, "verbose", "v", false, "print each extracted file")
	c.Flags().BoolVar(&overwrite, "overwrite", false, "overwrite existing files")
	c.Flags().IntVar(&stripComponents, "strip-components", 0, "strip N leading path components")

	return c
}
