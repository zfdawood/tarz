// Package ui provides terminal output utilities.
package ui

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/schollz/progressbar/v3"
	"github.com/dustin/go-humanize"
)

var (
	Success = color.New(color.FgGreen, color.Bold)
	Info    = color.New(color.FgCyan)
	Warn    = color.New(color.FgYellow)
	Err     = color.New(color.FgRed, color.Bold)
	Dim     = color.New(color.Faint)
	Bold    = color.New(color.Bold)
	Header  = color.New(color.FgMagenta, color.Bold)
)

// Banner prints the app header.
func Banner() {
	Header.Println("╔══════════════════════════════════╗")
	Header.Println("║         tarz — tar & gzip        ║")
	Header.Println("╚══════════════════════════════════╝")
	fmt.Println()
}

// NewProgressBar creates an indeterminate or sized progress bar.
func NewProgressBar(total int64, desc string) *progressbar.ProgressBar {
	return progressbar.NewOptions64(
		total,
		progressbar.OptionSetDescription(Info.Sprint(desc)),
		progressbar.OptionSetWriter(os.Stderr),
		progressbar.OptionShowBytes(true),
		progressbar.OptionSetWidth(30),
		progressbar.OptionThrottle(65*time.Millisecond),
		progressbar.OptionShowCount(),
		progressbar.OptionOnCompletion(func() { fmt.Fprint(os.Stderr, "\n") }),
		progressbar.OptionSetTheme(progressbar.Theme{
			Saucer:        "█",
			SaucerHead:    "█",
			SaucerPadding: "░",
			BarStart:      "[",
			BarEnd:        "]",
		}),
	)
}

// PrintEntry prints a formatted archive entry listing.
func PrintEntry(mode, modtime, size, name string, isDir bool) {
	if isDir {
		Info.Printf("%-10s  %s  %8s  ", mode, modtime, "")
		color.New(color.FgCyan, color.Bold).Println(name)
	} else {
		Dim.Printf("%-10s  %s  %8s  ", mode, modtime, size)
		fmt.Println(name)
	}
}

// PrintTable prints a simple key-value info table.
func PrintTable(rows [][2]string) {
	maxKey := 0
	for _, r := range rows {
		if len(r[0]) > maxKey {
			maxKey = len(r[0])
		}
	}
	for _, r := range rows {
		padding := strings.Repeat(" ", maxKey-len(r[0]))
		Bold.Printf("  %s%s  ", r[0], padding)
		fmt.Println(r[1])
	}
}

// HumanSize returns a human-readable size string.
func HumanSize(n int64) string {
	return humanize.Bytes(uint64(n))
}

// PrintSuccess prints a success message.
func PrintSuccess(format string, args ...any) {
	Success.Print("✔ ")
	fmt.Printf(format+"\n", args...)
}

// PrintError prints an error message.
func PrintError(format string, args ...any) {
	Err.Print("✘ ")
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}

// PrintWarn prints a warning.
func PrintWarn(format string, args ...any) {
	Warn.Print("⚠ ")
	fmt.Printf(format+"\n", args...)
}

// PrintInfo prints an informational line.
func PrintInfo(format string, args ...any) {
	Info.Print("• ")
	fmt.Printf(format+"\n", args...)
}

// Separator prints a horizontal rule.
func Separator() {
	Dim.Println(strings.Repeat("─", 60))
}
