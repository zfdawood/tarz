package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"tarz/internal/archive"
	"tarz/internal/ui"
)

// WatchCmd watches a directory and re-archives it when files change.
func WatchCmd() *cobra.Command {
	var (
		output   string
		interval int
		compress bool
		excludes []string
		maxKeep  int
	)

	c := &cobra.Command{
		Use:   "watch <directory>",
		Short: "Watch a directory and re-archive it when files change",
		Long: `Monitor a directory for changes and automatically create a new
timestamped archive whenever files are added, modified, or removed.

Archives are named: <output>-YYYYMMDD-HHMMSS.tar[.gz]

Use --max-keep to automatically prune old archives.

Examples:
  tarz watch ./src -o backups/src --interval 30
  tarz watch ./project -o snapshots/proj -z --max-keep 10
  tarz watch ./data -o /mnt/nas/data-backup -z --exclude "*.tmp"`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			watchDir := args[0]

			if _, err := os.Stat(watchDir); os.IsNotExist(err) {
				ui.PrintError("Directory not found: %s", watchDir)
				os.Exit(1)
			}

			if output == "" {
				base := filepath.Base(watchDir)
				output = base + "-backup"
			}

			ext := ".tar"
			if compress {
				ext = ".tar.gz"
			}

			ui.Banner()
			ui.PrintInfo("Watching: %s", watchDir)
			ui.PrintInfo("Output prefix: %s", output)
			ui.PrintInfo("Interval: %ds", interval)
			ui.PrintInfo("Compression: %v", compress)
			if maxKeep > 0 {
				ui.PrintInfo("Max archives to keep: %d", maxKeep)
			}
			fmt.Println()
			ui.Warn.Println("  Press Ctrl+C to stop.")
			fmt.Println()

			lastSnapshot := dirSnapshot(watchDir, excludes)
			lastArchive := ""

			ticker := time.NewTicker(time.Duration(interval) * time.Second)
			defer ticker.Stop()

			// Create an initial archive immediately
			dest := timestampedName(output, ext)
			if err := doArchive(watchDir, dest, compress, excludes); err != nil {
				ui.PrintError("Initial archive failed: %v", err)
			} else {
				lastArchive = dest
				ui.PrintSuccess("[%s] Created: %s", timeNow(), dest)
				if maxKeep > 0 {
					pruneArchives(output, ext, maxKeep)
				}
			}

			for range ticker.C {
				current := dirSnapshot(watchDir, excludes)
				if !snapshotsEqual(lastSnapshot, current) {
					dest := timestampedName(output, ext)
					if err := doArchive(watchDir, dest, compress, excludes); err != nil {
						ui.PrintError("[%s] Archive failed: %v", timeNow(), err)
						continue
					}
					lastArchive = dest
					_ = lastArchive
					lastSnapshot = current
					ui.PrintSuccess("[%s] Change detected — created: %s", timeNow(), dest)

					if maxKeep > 0 {
						pruneArchives(output, ext, maxKeep)
					}
				} else {
					ui.Dim.Printf("[%s] No changes\n", timeNow())
				}
			}

			return nil
		},
	}

	c.Flags().StringVarP(&output, "output", "o", "", "output filename prefix (default: <dir>-backup)")
	c.Flags().IntVar(&interval, "interval", 60, "check interval in seconds")
	c.Flags().BoolVarP(&compress, "compress", "z", false, "use gzip compression")
	c.Flags().StringArrayVar(&excludes, "exclude", nil, "exclude files matching pattern")
	c.Flags().IntVar(&maxKeep, "max-keep", 0, "maximum number of archives to keep (0=unlimited)")

	return c
}

// ── helpers ───────────────────────────────────────────────────────────────────

type fileState struct {
	size    int64
	modTime time.Time
}

// dirSnapshot walks a directory and records file sizes and mod times.
func dirSnapshot(dir string, excludes []string) map[string]fileState {
	snap := make(map[string]fileState)
	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		for _, pat := range excludes {
			if m, _ := filepath.Match(pat, filepath.Base(path)); m {
				if info.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
		}
		if !info.IsDir() {
			snap[path] = fileState{size: info.Size(), modTime: info.ModTime()}
		}
		return nil
	})
	return snap
}

func snapshotsEqual(a, b map[string]fileState) bool {
	if len(a) != len(b) {
		return false
	}
	for k, va := range a {
		vb, ok := b[k]
		if !ok || va.size != vb.size || !va.modTime.Equal(vb.modTime) {
			return false
		}
	}
	return true
}

func doArchive(src, dest string, compress bool, excludes []string) error {
	opts := archive.CreateOptions{
		Compress: compress,
		Excludes: excludes,
	}
	return archive.Create(dest, []string{src}, opts)
}

func timestampedName(prefix, ext string) string {
	ts := time.Now().Format("20060102-150405")
	return fmt.Sprintf("%s-%s%s", prefix, ts, ext)
}

func timeNow() string {
	return time.Now().Format("15:04:05")
}

// pruneArchives removes the oldest archives so only maxKeep remain.
func pruneArchives(prefix, ext string, maxKeep int) {
	dir := filepath.Dir(prefix)
	base := filepath.Base(prefix)

	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	var matches []string
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, base+"-") && strings.HasSuffix(name, ext) {
			matches = append(matches, filepath.Join(dir, name))
		}
	}

	// matches are already sorted lexicographically (timestamp-based names sort correctly)
	for len(matches) > maxKeep {
		oldest := matches[0]
		matches = matches[1:]
		if err := os.Remove(oldest); err == nil {
			ui.Dim.Printf("  pruned: %s\n", oldest)
		}
	}
}
