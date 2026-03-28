package cmd

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"tarz/internal/archive"
	"tarz/internal/ui"
)

func ListCmd() *cobra.Command {
	var (
		long   bool
		filter string
		sortBy string
	)

	c := &cobra.Command{
		Use:     "list <archive>",
		Short:   "List contents of a tar archive",
		Aliases: []string{"ls", "l"},
		Long: `List all entries in a tar or tar.gz archive.

Examples:
  tarz list archive.tar.gz
  tarz list archive.tar.gz -l
  tarz list archive.tar.gz --filter ".go"
  tarz list archive.tar.gz --sort size`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			src := args[0]

			if _, err := os.Stat(src); os.IsNotExist(err) {
				ui.PrintError("Archive not found: %s", src)
				os.Exit(1)
			}

			entries, err := archive.List(src)
			if err != nil {
				ui.PrintError("Failed to list archive: %v", err)
				os.Exit(1)
			}

			// Filter
			if filter != "" {
				var filtered []archive.Entry
				for _, e := range entries {
					if strings.Contains(e.Name, filter) {
						filtered = append(filtered, e)
					}
				}
				entries = filtered
			}

			// Sort
			switch sortBy {
			case "size":
				sort.Slice(entries, func(i, j int) bool { return entries[i].Size > entries[j].Size })
			case "name":
				sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
			case "time":
				sort.Slice(entries, func(i, j int) bool { return entries[i].ModTime.After(entries[j].ModTime) })
			}

			ui.Bold.Printf("Archive: %s  (%d entries)\n", src, len(entries))
			ui.Separator()

			if long {
				ui.Dim.Printf("%-10s  %-16s  %8s  %s\n", "MODE", "MODIFIED", "SIZE", "NAME")
				ui.Separator()
			}

			totalSize := int64(0)
			for _, e := range entries {
				if long {
					sizeStr := ""
					if !e.IsDir {
						sizeStr = ui.HumanSize(e.Size)
						totalSize += e.Size
					}
					ui.PrintEntry(
						e.Mode.String(),
						e.ModTime.Format("2006-01-02 15:04"),
						sizeStr,
						e.Name,
						e.IsDir,
					)
				} else {
					if e.IsDir {
						ui.Info.Println(e.Name)
					} else {
						fmt.Println(e.Name)
					}
				}
			}

			if long {
				ui.Separator()
				ui.Dim.Printf("Total uncompressed: %s\n", ui.HumanSize(totalSize))
			}

			return nil
		},
	}

	c.Flags().BoolVarP(&long, "long", "l", false, "show detailed listing")
	c.Flags().StringVar(&filter, "filter", "", "show only entries containing this string")
	c.Flags().StringVar(&sortBy, "sort", "", "sort by: name, size, time")

	return c
}
