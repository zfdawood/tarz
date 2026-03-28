package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/manifoldco/promptui"
	"github.com/spf13/cobra"
	"tarz/internal/archive"
	"tarz/internal/ui"
)

// InteractiveCmd launches the guided interactive mode.
func InteractiveCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "interactive",
		Aliases: []string{"i", "tui"},
		Short:   "Launch the interactive guided interface",
		Long: `Start an interactive prompt-driven session that guides you
through creating, extracting, listing, or inspecting archives step by step.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInteractive()
		},
	}
}

func runInteractive() error {
	ui.Banner()

	operations := []string{
		"Create archive (.tar or .tar.gz)",
		"Extract archive",
		"List archive contents",
		"Show archive info",
		"Gzip compress a file",
		"Gzip decompress a file",
		"Test .gz file integrity",
		"Quit",
	}

	for {
		prompt := promptui.Select{
			Label: "What would you like to do?",
			Items: operations,
			Size:  len(operations),
		}

		idx, _, err := prompt.Run()
		if err != nil {
			return nil
		}

		fmt.Println()

		var opErr error
		switch idx {
		case 0:
			opErr = interactiveCreate()
		case 1:
			opErr = interactiveExtract()
		case 2:
			opErr = interactiveList()
		case 3:
			opErr = interactiveInfo()
		case 4:
			opErr = interactiveGzipCompress()
		case 5:
			opErr = interactiveGzipDecompress()
		case 6:
			opErr = interactiveGzipTest()
		case 7:
			ui.PrintInfo("Goodbye!")
			return nil
		}

		if opErr != nil {
			ui.PrintError("%v", opErr)
		}

		fmt.Println()
		again := promptui.Prompt{
			Label:     "Do another operation? (y/n)",
			Default:   "y",
			AllowEdit: true,
		}
		ans, _ := again.Run()
		if strings.ToLower(strings.TrimSpace(ans)) != "y" {
			ui.PrintInfo("Goodbye!")
			return nil
		}
		fmt.Println()
	}
}

func promptString(label, def string) (string, error) {
	p := promptui.Prompt{
		Label:   label,
		Default: def,
	}
	return p.Run()
}

func promptBool(label string, def bool) bool {
	d := "n"
	if def {
		d = "y"
	}
	p := promptui.Prompt{
		Label:   label + " (y/n)",
		Default: d,
	}
	ans, _ := p.Run()
	return strings.ToLower(strings.TrimSpace(ans)) == "y"
}

// ── Create ────────────────────────────────────────────────────────────────────

func interactiveCreate() error {
	dest, err := promptString("Output archive path", "archive.tar.gz")
	if err != nil {
		return err
	}

	sourcesStr, err := promptString("Source paths (space-separated)", ".")
	if err != nil {
		return err
	}
	sources := strings.Fields(sourcesStr)
	if len(sources) == 0 {
		return fmt.Errorf("no sources provided")
	}

	compress := promptBool("Enable gzip compression?", strings.HasSuffix(dest, ".gz"))
	verbose := promptBool("Verbose output?", false)

	fmt.Println()
	ui.PrintInfo("Creating %s from: %s", dest, strings.Join(sources, ", "))

	opts := archive.CreateOptions{
		Compress: compress,
		Verbose:  verbose,
	}
	if err := archive.Create(dest, sources, opts); err != nil {
		return err
	}

	stat, _ := os.Stat(dest)
	if stat != nil {
		ui.PrintSuccess("Created: %s (%s)", dest, ui.HumanSize(stat.Size()))
	}
	return nil
}

// ── Extract ───────────────────────────────────────────────────────────────────

func interactiveExtract() error {
	src, err := promptString("Archive to extract", "")
	if err != nil {
		return err
	}
	if _, err := os.Stat(src); os.IsNotExist(err) {
		return fmt.Errorf("file not found: %s", src)
	}

	dest, err := promptString("Destination directory", ".")
	if err != nil {
		return err
	}

	overwrite := promptBool("Overwrite existing files?", false)
	verbose := promptBool("Verbose output?", false)

	fmt.Println()
	opts := archive.ExtractOptions{
		Dest:      dest,
		Verbose:   verbose,
		Overwrite: overwrite,
	}

	pb := ui.NewProgressBar(-1, "Extracting")
	opts.Progress = func(_ string, size int64) { pb.Add(int(size)) }

	if err := archive.Extract(src, opts); err != nil {
		pb.Clear()
		return err
	}
	ui.PrintSuccess("Extracted to: %s", dest)
	return nil
}

// ── List ──────────────────────────────────────────────────────────────────────

func interactiveList() error {
	src, err := promptString("Archive to list", "")
	if err != nil {
		return err
	}
	if _, err := os.Stat(src); os.IsNotExist(err) {
		return fmt.Errorf("file not found: %s", src)
	}

	long := promptBool("Detailed listing (size, mode, date)?", true)
	filter, _ := promptString("Filter (leave blank for all)", "")

	fmt.Println()

	entries, err := archive.List(src)
	if err != nil {
		return err
	}

	ui.Bold.Printf("Archive: %s  (%d entries)\n", src, len(entries))
	ui.Separator()

	if long {
		ui.Dim.Printf("%-10s  %-16s  %8s  %s\n", "MODE", "MODIFIED", "SIZE", "NAME")
		ui.Separator()
	}

	for _, e := range entries {
		if filter != "" && !strings.Contains(e.Name, filter) {
			continue
		}
		if long {
			sizeStr := ""
			if !e.IsDir {
				sizeStr = ui.HumanSize(e.Size)
			}
			ui.PrintEntry(e.Mode.String(), e.ModTime.Format("2006-01-02 15:04"), sizeStr, e.Name, e.IsDir)
		} else {
			if e.IsDir {
				ui.Info.Println(e.Name)
			} else {
				fmt.Println(e.Name)
			}
		}
	}
	return nil
}

// ── Info ──────────────────────────────────────────────────────────────────────

func interactiveInfo() error {
	src, err := promptString("Archive to inspect", "")
	if err != nil {
		return err
	}
	if _, err := os.Stat(src); os.IsNotExist(err) {
		return fmt.Errorf("file not found: %s", src)
	}

	info, err := archive.Info(src)
	if err != nil {
		return err
	}

	compression := "none (plain tar)"
	ratio := "N/A"
	if info.Compressed {
		compression = "gzip"
		if info.TotalSize > 0 {
			r := float64(info.CompressedSize) / float64(info.TotalSize) * 100
			ratio = fmt.Sprintf("%.1f%%", r)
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
		{"Ratio", ratio},
		{"Files", fmt.Sprintf("%d", info.FileCount)},
		{"Directories", fmt.Sprintf("%d", info.DirCount)},
		{"Symlinks", fmt.Sprintf("%d", info.SymlinkCount)},
	})
	ui.Separator()
	return nil
}

// ── Gzip compress ─────────────────────────────────────────────────────────────

func interactiveGzipCompress() error {
	src, err := promptString("File to compress", "")
	if err != nil {
		return err
	}
	stat, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("file not found: %s", src)
	}

	dest, err := promptString("Output .gz path", src+".gz")
	if err != nil {
		return err
	}
	keep := promptBool("Keep original file?", false)

	fmt.Println()
	pb := ui.NewProgressBar(stat.Size(), "Compressing")
	if err := archive.GzipCompress(src, dest, -1, func(n int64) { pb.Set64(n) }); err != nil {
		pb.Clear()
		return err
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
	return nil
}

// ── Gzip decompress ───────────────────────────────────────────────────────────

func interactiveGzipDecompress() error {
	src, err := promptString("File to decompress (.gz)", "")
	if err != nil {
		return err
	}
	if _, err := os.Stat(src); os.IsNotExist(err) {
		return fmt.Errorf("file not found: %s", src)
	}

	defaultDest := strings.TrimSuffix(src, ".gz")
	dest, err := promptString("Output path", defaultDest)
	if err != nil {
		return err
	}
	keep := promptBool("Keep original .gz file?", false)

	fmt.Println()
	pb := ui.NewProgressBar(-1, "Decompressing")
	if err := archive.GzipDecompress(src, dest, func(n int64) { pb.Set64(n) }); err != nil {
		pb.Clear()
		return err
	}

	if outStat, err := os.Stat(dest); err == nil {
		ui.PrintSuccess("Written: %s (%s)", dest, ui.HumanSize(outStat.Size()))
	}
	if !keep {
		os.Remove(src)
	}
	return nil
}

// ── Gzip test ─────────────────────────────────────────────────────────────────

func interactiveGzipTest() error {
	pathsStr, err := promptString("File(s) to test (space-separated)", "")
	if err != nil {
		return err
	}

	paths := strings.Fields(pathsStr)
	if len(paths) == 0 {
		return fmt.Errorf("no files specified")
	}

	fmt.Println()
	allOK := true
	for _, p := range paths {
		absPath, _ := filepath.Abs(p)
		f, err := os.Open(absPath)
		if err != nil {
			ui.PrintError("%s: cannot open", p)
			allOK = false
			continue
		}

		// Re-use the archive package indirectly via a raw gzip read.
		tmpDest := os.DevNull
		testErr := archive.GzipDecompress(absPath, tmpDest, nil)
		f.Close()

		if testErr != nil {
			ui.PrintError("%s: INVALID -- %v", p, testErr)
			allOK = false
		} else {
			ui.PrintSuccess("%s: OK", p)
		}
	}

	if !allOK {
		return fmt.Errorf("one or more files failed integrity check")
	}
	return nil
}
