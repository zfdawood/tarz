package cmd

import (
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"tarz/internal/ui"
)

// SplitCmd splits a large archive into fixed-size chunks.
func SplitCmd() *cobra.Command {
	var (
		chunkSize string
		prefix    string
	)

	c := &cobra.Command{
		Use:   "split <archive>",
		Short: "Split a large archive into fixed-size chunks",
		Long: `Split a tar or tar.gz archive into numbered chunk files.
Chunks can later be reassembled with 'tarz join'.

Size suffixes: B, KB, MB, GB  (e.g. 100MB, 1GB, 512KB)

Examples:
  tarz split huge.tar.gz --size 100MB
  tarz split archive.tar --size 512KB --prefix part_`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			src := args[0]

			stat, err := os.Stat(src)
			if err != nil {
				ui.PrintError("File not found: %s", src)
				os.Exit(1)
			}

			chunkBytes, err := parseSize(chunkSize)
			if err != nil {
				return fmt.Errorf("invalid size %q: %w", chunkSize, err)
			}

			if prefix == "" {
				prefix = strings.TrimSuffix(src, filepath.Ext(src)) + ".part"
			}

			totalSize := stat.Size()
			numParts := int(math.Ceil(float64(totalSize) / float64(chunkBytes)))

			ui.PrintInfo("Splitting %s (%s) into %d parts of %s each",
				src, ui.HumanSize(totalSize), numParts, ui.HumanSize(chunkBytes))
			fmt.Println()

			f, err := os.Open(src)
			if err != nil {
				return fmt.Errorf("open: %w", err)
			}
			defer f.Close()

			width := len(strconv.Itoa(numParts))
			pb := ui.NewProgressBar(totalSize, "Splitting")

			for i := 0; i < numParts; i++ {
				partName := fmt.Sprintf("%s%0*d", prefix, width, i+1)
				written, err := writeChunk(f, partName, chunkBytes, func(n int64) {
					pb.Add(int(n))
				})
				if err != nil {
					return fmt.Errorf("writing part %d: %w", i+1, err)
				}
				ui.Dim.Printf("  wrote %s (%s)\n", partName, ui.HumanSize(written))
			}

			fmt.Println()
			ui.PrintSuccess("Split into %d files with prefix %q", numParts, prefix)
			ui.PrintInfo("Reassemble with: tarz join %s01 -o %s", prefix, src)
			return nil
		},
	}

	c.Flags().StringVar(&chunkSize, "size", "100MB", "size of each chunk (e.g. 100MB, 1GB)")
	c.Flags().StringVar(&prefix, "prefix", "", "output filename prefix (default: <archive>.part)")
	return c
}

// JoinCmd reassembles chunks created by split.
func JoinCmd() *cobra.Command {
	var (
		output    string
		deleteAfter bool
	)

	c := &cobra.Command{
		Use:   "join <first-chunk>",
		Short: "Reassemble chunks created by 'tarz split'",
		Long: `Join numbered chunk files back into a single archive.
Provide the first chunk; tarz will find and join all sibling chunks
in numeric order.

Examples:
  tarz join archive.part01 -o archive.tar.gz
  tarz join backup.part001 --delete-after`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			first := args[0]

			// Auto-discover sibling chunks
			chunks, err := findChunks(first)
			if err != nil {
				return err
			}
			if len(chunks) == 0 {
				return fmt.Errorf("no chunk files found matching %s", first)
			}

			if output == "" {
				// Guess output name: strip the numeric suffix
				output = guessOutputName(first)
			}

			// Calculate total size
			totalSize := int64(0)
			for _, c := range chunks {
				if fi, err := os.Stat(c); err == nil {
					totalSize += fi.Size()
				}
			}

			ui.PrintInfo("Joining %d chunks -> %s (%s total)", len(chunks), output, ui.HumanSize(totalSize))
			for _, c := range chunks {
				ui.Dim.Printf("  %s\n", c)
			}
			fmt.Println()

			out, err := os.Create(output)
			if err != nil {
				return fmt.Errorf("create output: %w", err)
			}
			defer out.Close()

			pb := ui.NewProgressBar(totalSize, "Joining")

			for _, chunk := range chunks {
				f, err := os.Open(chunk)
				if err != nil {
					return fmt.Errorf("open chunk %s: %w", chunk, err)
				}

				buf := make([]byte, 64*1024)
				for {
					n, err := f.Read(buf)
					if n > 0 {
						if _, werr := out.Write(buf[:n]); werr != nil {
							f.Close()
							return werr
						}
						pb.Add(n)
					}
					if err == io.EOF {
						break
					}
					if err != nil {
						f.Close()
						return err
					}
				}
				f.Close()
			}

			fmt.Println()
			ui.PrintSuccess("Assembled: %s (%s)", output, ui.HumanSize(totalSize))

			if deleteAfter {
				for _, chunk := range chunks {
					os.Remove(chunk)
				}
				ui.PrintInfo("Deleted %d chunk files", len(chunks))
			}
			return nil
		},
	}

	c.Flags().StringVarP(&output, "output", "o", "", "output filename (auto-detected if omitted)")
	c.Flags().BoolVar(&deleteAfter, "delete-after", false, "delete chunk files after joining")
	return c
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func writeChunk(r io.Reader, path string, size int64, progress func(int64)) (int64, error) {
	f, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	buf := make([]byte, 64*1024)
	remaining := size
	written := int64(0)
	for remaining > 0 {
		toRead := int64(len(buf))
		if toRead > remaining {
			toRead = remaining
		}
		n, err := r.Read(buf[:toRead])
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				return written, werr
			}
			written += int64(n)
			remaining -= int64(n)
			if progress != nil {
				progress(int64(n))
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return written, err
		}
	}
	return written, nil
}

// findChunks locates all chunk siblings of the given first chunk.
func findChunks(first string) ([]string, error) {
	dir := filepath.Dir(first)
	base := filepath.Base(first)

	// Strip trailing digits to get the common prefix
	i := len(base)
	for i > 0 && base[i-1] >= '0' && base[i-1] <= '9' {
		i--
	}
	prefix := base[:i]

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read directory: %w", err)
	}

	var chunks []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasPrefix(name, prefix) {
			suffix := name[len(prefix):]
			if isAllDigits(suffix) {
				chunks = append(chunks, filepath.Join(dir, name))
			}
		}
	}

	sort.Strings(chunks)
	return chunks, nil
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func guessOutputName(first string) string {
	base := filepath.Base(first)
	// Strip trailing digits and dots/underscores
	i := len(base)
	for i > 0 && (base[i-1] >= '0' && base[i-1] <= '9') {
		i--
	}
	// Also strip a common separator like _ or .
	if i > 0 && (base[i-1] == '_' || base[i-1] == '.' || base[i-1] == '-') {
		i--
	}
	name := base[:i]
	dir := filepath.Dir(first)
	return filepath.Join(dir, name)
}

// parseSize converts strings like "100MB", "1GB", "512KB" to bytes.
func parseSize(s string) (int64, error) {
	s = strings.TrimSpace(strings.ToUpper(s))
	suffixes := map[string]int64{
		"B":  1,
		"KB": 1024,
		"MB": 1024 * 1024,
		"GB": 1024 * 1024 * 1024,
		"TB": 1024 * 1024 * 1024 * 1024,
	}
	for suffix, mult := range suffixes {
		if strings.HasSuffix(s, suffix) {
			numStr := strings.TrimSuffix(s, suffix)
			n, err := strconv.ParseFloat(strings.TrimSpace(numStr), 64)
			if err != nil {
				return 0, err
			}
			return int64(n * float64(mult)), nil
		}
	}
	// Plain number = bytes
	n, err := strconv.ParseInt(s, 10, 64)
	return n, err
}
