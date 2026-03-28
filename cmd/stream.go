package cmd

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// StreamCmd provides streaming tar operations via stdin/stdout.
func StreamCmd() *cobra.Command {
	s := &cobra.Command{
		Use:   "stream",
		Short: "Stream archive data via stdin/stdout (pipe-friendly)",
		Long: `Streaming operations for use in shell pipelines.

Examples:
  # Pack a directory and stream to stdout, redirect to file or SSH:
  tarz stream pack ./mydir > archive.tar.gz
  tarz stream pack ./mydir | ssh host "cat > backup.tar.gz"

  # Unpack from stdin:
  cat archive.tar.gz | tarz stream unpack -o ./dest
  ssh host "cat backup.tar.gz" | tarz stream unpack -o ./restore

  # Recompress: convert plain tar to tar.gz via pipe:
  cat archive.tar | tarz stream compress > archive.tar.gz

  # Decompress to stdout:
  tarz stream decompress archive.tar.gz | tar -t`,
	}

	s.AddCommand(streamPackCmd(), streamUnpackCmd(), streamCompressCmd(), streamDecompressCmd())
	return s
}

func streamPackCmd() *cobra.Command {
	var (
		compress bool
		excludes []string
	)

	c := &cobra.Command{
		Use:   "pack <source>...",
		Short: "Pack files/dirs and write tar stream to stdout",
		Long: `Pack one or more files or directories into a tar stream written to stdout.
Use -z to add gzip compression.

Examples:
  tarz stream pack ./mydir > out.tar.gz
  tarz stream pack ./src ./config -z | ssh server "cat > backup.tar.gz"`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var w io.Writer = os.Stdout

			if compress {
				gw := gzip.NewWriter(os.Stdout)
				defer gw.Close()
				w = gw
			}

			tw := tar.NewWriter(w)
			defer tw.Close()

			for _, src := range args {
				if err := streamAddPath(tw, src, excludes); err != nil {
					fmt.Fprintf(os.Stderr, "error adding %s: %v\n", src, err)
					os.Exit(1)
				}
			}
			return nil
		},
	}

	c.Flags().BoolVarP(&compress, "compress", "z", false, "apply gzip compression")
	c.Flags().StringArrayVar(&excludes, "exclude", nil, "exclude files matching pattern")
	return c
}

func streamUnpackCmd() *cobra.Command {
	var (
		dest      string
		overwrite bool
	)

	c := &cobra.Command{
		Use:   "unpack",
		Short: "Read a tar stream from stdin and extract it",
		Long: `Extract a tar (or tar.gz) stream from stdin.

Examples:
  cat archive.tar.gz | tarz stream unpack -o ./output
  ssh server "cat backup.tar.gz" | tarz stream unpack -o ./restore`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if dest == "" {
				dest = "."
			}
			if err := os.MkdirAll(dest, 0755); err != nil {
				return fmt.Errorf("create dest: %w", err)
			}

			// Peek at first bytes to detect gzip magic
			peek := make([]byte, 2)
			n, err := os.Stdin.Read(peek)
			if err != nil && err != io.EOF {
				return err
			}

			var r io.Reader
			combined := io.MultiReader(strings.NewReader(string(peek[:n])), os.Stdin)

			if n >= 2 && peek[0] == 0x1f && peek[1] == 0x8b {
				gr, err := gzip.NewReader(combined)
				if err != nil {
					return fmt.Errorf("gzip reader: %w", err)
				}
				defer gr.Close()
				r = gr
			} else {
				r = combined
			}

			tr := tar.NewReader(r)
			count := 0
			for {
				hdr, err := tr.Next()
				if err == io.EOF {
					break
				}
				if err != nil {
					return fmt.Errorf("read entry: %w", err)
				}

				target := filepath.Join(dest, filepath.FromSlash(hdr.Name))
				if !strings.HasPrefix(filepath.Clean(target), filepath.Clean(dest)) {
					fmt.Fprintf(os.Stderr, "skip (path traversal): %s\n", hdr.Name)
					continue
				}

				switch hdr.Typeflag {
				case tar.TypeDir:
					os.MkdirAll(target, hdr.FileInfo().Mode())
				case tar.TypeReg, tar.TypeRegA:
					if !overwrite {
						if _, err := os.Stat(target); err == nil {
							fmt.Fprintf(os.Stderr, "skip (exists): %s\n", target)
							continue
						}
					}
					os.MkdirAll(filepath.Dir(target), 0755)
					f, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, hdr.FileInfo().Mode())
					if err != nil {
						return err
					}
					if _, err := io.Copy(f, tr); err != nil {
						f.Close()
						return err
					}
					f.Close()
					count++
				case tar.TypeSymlink:
					os.Remove(target)
					os.Symlink(hdr.Linkname, target)
				}
			}

			fmt.Fprintf(os.Stderr, "extracted %d files to %s\n", count, dest)
			return nil
		},
	}

	c.Flags().StringVarP(&dest, "output", "o", "", "destination directory")
	c.Flags().BoolVar(&overwrite, "overwrite", false, "overwrite existing files")
	return c
}

func streamCompressCmd() *cobra.Command {
	var level int

	c := &cobra.Command{
		Use:   "compress [file]",
		Short: "Gzip-compress stdin (or a file) to stdout",
		Long: `Read from stdin (or a file) and write gzip-compressed data to stdout.

Examples:
  cat archive.tar | tarz stream compress > archive.tar.gz
  tarz stream compress large.tar > large.tar.gz`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var r io.Reader = os.Stdin
			if len(args) == 1 {
				f, err := os.Open(args[0])
				if err != nil {
					return err
				}
				defer f.Close()
				r = f
			}

			gw, err := gzip.NewWriterLevel(os.Stdout, level)
			if err != nil {
				return err
			}
			defer gw.Close()

			if _, err := io.Copy(gw, r); err != nil {
				return err
			}
			return nil
		},
	}

	c.Flags().IntVarP(&level, "level", "l", gzip.DefaultCompression, "compression level 1-9")
	return c
}

func streamDecompressCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "decompress [file.gz]",
		Short: "Gzip-decompress stdin (or a file) to stdout",
		Long: `Decompress gzip data from stdin (or a .gz file) and write to stdout.

Examples:
  cat archive.tar.gz | tarz stream decompress | tar -t
  tarz stream decompress backup.tar.gz > backup.tar`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var r io.Reader = os.Stdin
			if len(args) == 1 {
				f, err := os.Open(args[0])
				if err != nil {
					return err
				}
				defer f.Close()
				r = f
			}

			gr, err := gzip.NewReader(r)
			if err != nil {
				return fmt.Errorf("not a valid gzip stream: %w", err)
			}
			defer gr.Close()

			if _, err := io.Copy(os.Stdout, gr); err != nil {
				return err
			}
			return nil
		},
	}
}

// streamAddPath walks a source path and writes entries to a tar writer.
func streamAddPath(tw *tar.Writer, src string, excludes []string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		for _, pat := range excludes {
			if matched, _ := filepath.Match(pat, filepath.Base(path)); matched {
				if info.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
		}

		hdr := &tar.Header{
			Name:    filepath.ToSlash(path),
			Mode:    int64(info.Mode()),
			ModTime: info.ModTime(),
			Size:    info.Size(),
		}

		if info.IsDir() {
			hdr.Typeflag = tar.TypeDir
			hdr.Size = 0
		} else if info.Mode()&os.ModeSymlink != 0 {
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			hdr.Typeflag = tar.TypeSymlink
			hdr.Linkname = link
			hdr.Size = 0
		} else {
			hdr.Typeflag = tar.TypeReg
		}

		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}

		if hdr.Typeflag == tar.TypeReg {
			f, err := os.Open(path)
			if err != nil {
				return err
			}
			defer f.Close()
			_, err = io.Copy(tw, f)
			return err
		}
		return nil
	})
}

// suppress unused import warning for time (used implicitly via tar.Header)
var _ = time.Now
