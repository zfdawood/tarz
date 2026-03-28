package cmd

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"tarz/internal/ui"
)

// CatCmd extracts and prints a single file from an archive to stdout.
func CatCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "cat <archive> <entry-path>",
		Short:   "Print a single file from an archive to stdout",
		Aliases: []string{"show", "print"},
		Long: `Extract and print a single entry from a tar archive to stdout
without extracting the entire archive.

Examples:
  tarz cat archive.tar.gz README.md
  tarz cat project.tar.gz src/main.go | grep "func main"
  tarz cat backup.tar.gz config.json | jq .`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			archivePath := args[0]
			target := filepath.ToSlash(args[1])

			f, err := os.Open(archivePath)
			if err != nil {
				ui.PrintError("Cannot open archive: %v", err)
				os.Exit(1)
			}
			defer f.Close()

			var r io.Reader = f
			if isGzippedPath(archivePath) {
				gr, err := gzip.NewReader(f)
				if err != nil {
					return fmt.Errorf("gzip reader: %w", err)
				}
				defer gr.Close()
				r = gr
			}

			tr := tar.NewReader(r)
			for {
				hdr, err := tr.Next()
				if err == io.EOF {
					break
				}
				if err != nil {
					return fmt.Errorf("reading archive: %w", err)
				}

				name := filepath.ToSlash(hdr.Name)
				// Match exactly or with/without leading ./
				if name == target ||
					strings.TrimPrefix(name, "./") == strings.TrimPrefix(target, "./") {

					if hdr.Typeflag == tar.TypeDir {
						return fmt.Errorf("%s is a directory", target)
					}
					if hdr.Typeflag == tar.TypeSymlink {
						fmt.Fprintf(os.Stderr, "(symlink -> %s)\n", hdr.Linkname)
						return nil
					}

					_, err = io.Copy(os.Stdout, tr)
					return err
				}
			}

			ui.PrintError("Entry not found in archive: %s", target)
			os.Exit(1)
			return nil
		},
	}
}

// ExtractFilesCmd extracts specific named files from an archive.
func ExtractFilesCmd() *cobra.Command {
	var (
		dest      string
		overwrite bool
		flatten   bool
	)

	c := &cobra.Command{
		Use:   "extract-files <archive> <entry>...",
		Short: "Extract specific files from an archive by name",
		Long: `Extract one or more named entries from an archive without unpacking everything.

Examples:
  tarz extract-files archive.tar.gz README.md LICENSE
  tarz extract-files backup.tar.gz config/app.yaml -o ./restored
  tarz extract-files project.tar.gz src/main.go src/util.go --flatten`,
		Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			archivePath := args[0]
			targets := make(map[string]bool)
			for _, t := range args[1:] {
				targets[filepath.ToSlash(t)] = true
				targets[strings.TrimPrefix(filepath.ToSlash(t), "./")] = true
			}

			if dest == "" {
				dest = "."
			}

			f, err := os.Open(archivePath)
			if err != nil {
				ui.PrintError("Cannot open archive: %v", err)
				os.Exit(1)
			}
			defer f.Close()

			var r io.Reader = f
			if isGzippedPath(archivePath) {
				gr, err := gzip.NewReader(f)
				if err != nil {
					return fmt.Errorf("gzip reader: %w", err)
				}
				defer gr.Close()
				r = gr
			}

			found := 0
			tr := tar.NewReader(r)
			for {
				hdr, err := tr.Next()
				if err == io.EOF {
					break
				}
				if err != nil {
					return fmt.Errorf("reading archive: %w", err)
				}

				name := filepath.ToSlash(hdr.Name)
				clean := strings.TrimPrefix(name, "./")

				if !targets[name] && !targets[clean] {
					continue
				}

				if hdr.Typeflag == tar.TypeDir {
					continue
				}

				outPath := ""
				if flatten {
					outPath = filepath.Join(dest, filepath.Base(hdr.Name))
				} else {
					outPath = filepath.Join(dest, filepath.FromSlash(clean))
				}

				if !overwrite {
					if _, err := os.Stat(outPath); err == nil {
						ui.PrintWarn("Skipping (exists): %s", outPath)
						continue
					}
				}

				if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
					return err
				}

				out, err := os.OpenFile(outPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, hdr.FileInfo().Mode())
				if err != nil {
					return err
				}

				if _, err := io.Copy(out, tr); err != nil {
					out.Close()
					return err
				}
				out.Close()

				ui.PrintSuccess("Extracted: %s -> %s", clean, outPath)
				found++
			}

			if found == 0 {
				ui.PrintWarn("No matching entries found in archive")
				os.Exit(1)
			}
			return nil
		},
	}

	c.Flags().StringVarP(&dest, "output", "o", "", "destination directory")
	c.Flags().BoolVar(&overwrite, "overwrite", false, "overwrite existing files")
	c.Flags().BoolVar(&flatten, "flatten", false, "ignore directory structure, extract to flat dest")
	return c
}

func isGzippedPath(path string) bool {
	lower := strings.ToLower(path)
	return strings.HasSuffix(lower, ".tar.gz") ||
		strings.HasSuffix(lower, ".tgz") ||
		strings.HasSuffix(lower, ".gz")
}
