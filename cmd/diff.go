package cmd

import (
	"fmt"
	"os"
	"sort"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"tarz/internal/archive"
	"tarz/internal/ui"
)

// DiffCmd compares two archives and shows what differs.
func DiffCmd() *cobra.Command {
	var (
		namesOnly  bool
		ignoreTime bool
	)

	c := &cobra.Command{
		Use:   "diff <archive-a> <archive-b>",
		Short: "Compare the contents of two archives",
		Long: `Diff two tar (or tar.gz) archives and report:
  - Files only in archive A  (removed)
  - Files only in archive B  (added)
  - Files present in both but with different sizes or timestamps (modified)

Examples:
  tarz diff v1.tar.gz v2.tar.gz
  tarz diff old.tar new.tar --names-only
  tarz diff a.tar.gz b.tar.gz --ignore-time`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			srcA, srcB := args[0], args[1]

			for _, p := range []string{srcA, srcB} {
				if _, err := os.Stat(p); os.IsNotExist(err) {
					ui.PrintError("File not found: %s", p)
					os.Exit(1)
				}
			}

			entriesA, err := archive.List(srcA)
			if err != nil {
				return fmt.Errorf("reading %s: %w", srcA, err)
			}
			entriesB, err := archive.List(srcB)
			if err != nil {
				return fmt.Errorf("reading %s: %w", srcB, err)
			}

			mapA := make(map[string]archive.Entry, len(entriesA))
			mapB := make(map[string]archive.Entry, len(entriesB))
			for _, e := range entriesA {
				mapA[e.Name] = e
			}
			for _, e := range entriesB {
				mapB[e.Name] = e
			}

			type diffLine struct {
				symbol string
				color  *color.Color
				name   string
				detail string
			}
			var lines []diffLine

			// Only in A (removed)
			for name := range mapA {
				if _, ok := mapB[name]; !ok {
					lines = append(lines, diffLine{"-", color.New(color.FgRed), name, "removed"})
				}
			}

			// Only in B (added)
			for name := range mapB {
				if _, ok := mapA[name]; !ok {
					lines = append(lines, diffLine{"+", color.New(color.FgGreen), name, "added"})
				}
			}

			// Present in both — check for modifications
			for name, eA := range mapA {
				eB, ok := mapB[name]
				if !ok {
					continue
				}

				var reasons []string
				if eA.Size != eB.Size {
					reasons = append(reasons, fmt.Sprintf("size %s -> %s",
						ui.HumanSize(eA.Size), ui.HumanSize(eB.Size)))
				}
				if !ignoreTime && !eA.ModTime.Equal(eB.ModTime) {
					reasons = append(reasons, fmt.Sprintf("mtime %s -> %s",
						eA.ModTime.Format("2006-01-02 15:04:05"),
						eB.ModTime.Format("2006-01-02 15:04:05")))
				}
				if eA.Mode != eB.Mode {
					reasons = append(reasons, fmt.Sprintf("mode %s -> %s",
						eA.Mode, eB.Mode))
				}

				if len(reasons) > 0 {
					detail := ""
					if !namesOnly {
						detail = fmt.Sprintf("(%s)", joinStrings(reasons, "; "))
					}
					lines = append(lines, diffLine{"~", color.New(color.FgYellow), name, detail})
				}
			}

			// Sort output by filename
			sort.Slice(lines, func(i, j int) bool { return lines[i].name < lines[j].name })

			// Header
			fmt.Println()
			ui.Bold.Printf("  A: %s\n", srcA)
			ui.Bold.Printf("  B: %s\n", srcB)
			ui.Separator()
			ui.Dim.Printf("  %-4s %s\n", "SYM", "NAME / DETAIL")
			ui.Separator()

			added, removed, modified := 0, 0, 0
			for _, l := range lines {
				switch l.symbol {
				case "+":
					added++
				case "-":
					removed++
				case "~":
					modified++
				}
				l.color.Printf("  %s  ", l.symbol)
				if namesOnly || l.detail == "" {
					fmt.Println(l.name)
				} else {
					fmt.Printf("%s  ", l.name)
					ui.Dim.Println(l.detail)
				}
			}

			if len(lines) == 0 {
				ui.PrintSuccess("Archives are identical")
			} else {
				fmt.Println()
				ui.Separator()
				fmt.Printf("  ")
				color.New(color.FgGreen).Printf("+%d added  ", added)
				color.New(color.FgRed).Printf("-%d removed  ", removed)
				color.New(color.FgYellow).Printf("~%d modified\n", modified)
			}
			fmt.Println()
			return nil
		},
	}

	c.Flags().BoolVar(&namesOnly, "names-only", false, "show only filenames, not change details")
	c.Flags().BoolVar(&ignoreTime, "ignore-time", false, "ignore modification time differences")
	return c
}

func joinStrings(ss []string, sep string) string {
	result := ""
	for i, s := range ss {
		if i > 0 {
			result += sep
		}
		result += s
	}
	return result
}
