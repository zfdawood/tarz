package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/manifoldco/promptui"
	"github.com/spf13/cobra"
	"tarz/internal/config"
	"tarz/internal/ui"
)

// ConfigCmd manages persistent user configuration.
func ConfigCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "config",
		Short: "View and edit tarz configuration",
		Long: `Manage tarz's persistent configuration stored in ~/.tarz.json.

Sub-commands:
  show    Print current configuration
  set     Set a specific key/value pair
  reset   Restore all defaults
  edit    Interactive guided editor`,
	}

	c.AddCommand(configShowCmd(), configSetCmd(), configResetCmd(), configEditCmd())
	return c
}

func configShowCmd() *cobra.Command {
	var asJSON bool

	c := &cobra.Command{
		Use:   "show",
		Short: "Print current configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}

			if asJSON {
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(cfg)
			}

			fmt.Println()
			ui.Header.Println("  tarz Configuration")
			ui.PrintInfo("Config file: %s", config.Path())
			ui.Separator()
			ui.PrintTable([][2]string{
				{"compression_level", compressionLevelLabel(cfg.DefaultCompressionLevel)},
				{"default_excludes", strings.Join(cfg.DefaultExcludes, ", ")},
				{"default_extract_dir", cfg.DefaultExtractDir},
				{"always_overwrite", boolStr(cfg.AlwaysOverwrite)},
				{"verbose", boolStr(cfg.Verbose)},
				{"show_progress", boolStr(cfg.ShowProgress)},
				{"use_color", boolStr(cfg.UseColor)},
				{"default_chunk_size", cfg.DefaultChunkSize},
			})
			ui.Separator()
			fmt.Println()
			return nil
		},
	}

	c.Flags().BoolVar(&asJSON, "json", false, "output as JSON")
	return c
}

func configSetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "set <key> <value>",
		Short: "Set a configuration value",
		Long: `Set a single configuration key to a value.

Available keys:
  compression_level   integer: -1 (default), 1 (fast) to 9 (best)
  default_extract_dir string: directory path
  always_overwrite    bool: true/false
  verbose             bool: true/false
  show_progress       bool: true/false
  use_color           bool: true/false
  default_chunk_size  string: e.g. 100MB, 1GB
  default_excludes    comma-separated patterns: e.g. .DS_Store,.git,*.log

Examples:
  tarz config set compression_level 9
  tarz config set verbose true
  tarz config set default_excludes ".DS_Store,.git,*.log"`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := args[0]
			val := args[1]

			cfg, err := config.Load()
			if err != nil {
				return err
			}

			switch key {
			case "compression_level":
				n, err := strconv.Atoi(val)
				if err != nil {
					return fmt.Errorf("compression_level must be an integer")
				}
				cfg.DefaultCompressionLevel = n

			case "default_extract_dir":
				cfg.DefaultExtractDir = val

			case "always_overwrite":
				cfg.AlwaysOverwrite = parseBool(val)

			case "verbose":
				cfg.Verbose = parseBool(val)

			case "show_progress":
				cfg.ShowProgress = parseBool(val)

			case "use_color":
				cfg.UseColor = parseBool(val)

			case "default_chunk_size":
				cfg.DefaultChunkSize = val

			case "default_excludes":
				parts := strings.Split(val, ",")
				var patterns []string
				for _, p := range parts {
					if t := strings.TrimSpace(p); t != "" {
						patterns = append(patterns, t)
					}
				}
				cfg.DefaultExcludes = patterns

			default:
				return fmt.Errorf("unknown config key %q", key)
			}

			if err := config.Save(cfg); err != nil {
				return fmt.Errorf("saving config: %w", err)
			}

			ui.PrintSuccess("Set %s = %s", key, val)
			return nil
		},
	}
}

func configResetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "reset",
		Short: "Restore all configuration to defaults",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := config.Reset(); err != nil {
				return err
			}
			ui.PrintSuccess("Configuration reset to defaults (%s)", config.Path())
			return nil
		},
	}
}

func configEditCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "edit",
		Short: "Interactively edit configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}

			ui.Banner()
			ui.Bold.Println("  Interactive Configuration Editor")
			fmt.Println("  Press Enter to keep the current value.")
			fmt.Println()

			// Compression level
			levelSelect := promptui.Select{
				Label: fmt.Sprintf("Compression level (current: %s)", compressionLevelLabel(cfg.DefaultCompressionLevel)),
				Items: []string{
					"-1  Default (balanced)",
					"1   Fastest (lowest compression)",
					"5   Balanced",
					"9   Best compression (slowest)",
				},
			}
			levelIdx, _, err := levelSelect.Run()
			if err == nil {
				levels := []int{-1, 1, 5, 9}
				cfg.DefaultCompressionLevel = levels[levelIdx]
			}

			// Extract dir
			p := promptui.Prompt{
				Label:   fmt.Sprintf("Default extract directory (current: %s)", cfg.DefaultExtractDir),
				Default: cfg.DefaultExtractDir,
			}
			if val, err := p.Run(); err == nil && val != "" {
				cfg.DefaultExtractDir = val
			}

			// Chunk size
			p = promptui.Prompt{
				Label:   fmt.Sprintf("Default split chunk size (current: %s)", cfg.DefaultChunkSize),
				Default: cfg.DefaultChunkSize,
			}
			if val, err := p.Run(); err == nil && val != "" {
				cfg.DefaultChunkSize = val
			}

			// Excludes
			p = promptui.Prompt{
				Label:   "Default excludes (comma-separated)",
				Default: strings.Join(cfg.DefaultExcludes, ","),
			}
			if val, err := p.Run(); err == nil {
				parts := strings.Split(val, ",")
				var patterns []string
				for _, part := range parts {
					if t := strings.TrimSpace(part); t != "" {
						patterns = append(patterns, t)
					}
				}
				cfg.DefaultExcludes = patterns
			}

			// Booleans via select
			for _, item := range []struct {
				label   string
				current *bool
			}{
				{"Always overwrite on extract", &cfg.AlwaysOverwrite},
				{"Verbose output by default", &cfg.Verbose},
				{"Show progress bars", &cfg.ShowProgress},
				{"Use color output", &cfg.UseColor},
			} {
				cur := "no"
				if *item.current {
					cur = "yes"
				}
				sel := promptui.Select{
					Label: fmt.Sprintf("%s (current: %s)", item.label, cur),
					Items: []string{"yes", "no"},
				}
				idx, _, err := sel.Run()
				if err == nil {
					*item.current = idx == 0
				}
			}

			if err := config.Save(cfg); err != nil {
				return fmt.Errorf("saving config: %w", err)
			}

			fmt.Println()
			ui.PrintSuccess("Configuration saved to %s", config.Path())
			return nil
		},
	}
}

// ── helpers ───────────────────────────────────────────────────────────────────

func compressionLevelLabel(level int) string {
	switch level {
	case -1:
		return "-1 (default)"
	case 1:
		return "1 (fastest)"
	case 9:
		return "9 (best)"
	default:
		return strconv.Itoa(level)
	}
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func parseBool(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	return s == "true" || s == "1" || s == "yes" || s == "on"
}
