// Package archive provides core tar and gzip operations.
package archive

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Entry represents a file entry inside a tar archive.
type Entry struct {
	Name     string
	Size     int64
	Mode     os.FileMode
	ModTime  time.Time
	IsDir    bool
	LinkName string
	Typeflag byte
}

// CreateOptions configures archive creation.
type CreateOptions struct {
	Compress    bool // use gzip compression
	Verbose     bool
	Dereference bool     // follow symlinks
	Excludes    []string // glob patterns to exclude
	Progress    func(path string, written int64)
}

// ExtractOptions configures archive extraction.
type ExtractOptions struct {
	Dest            string // destination directory
	Verbose         bool
	StripComponents int // strip N leading path components
	Overwrite       bool
	Progress        func(path string, size int64)
}

// Create builds a tar archive from the given source paths.
func Create(dest string, sources []string, opts CreateOptions) error {
	f, err := os.Create(dest)
	if err != nil {
		return fmt.Errorf("create destination: %w", err)
	}
	defer f.Close()

	var w io.Writer = f

	if opts.Compress {
		gw := gzip.NewWriter(f)
		defer gw.Close()
		w = gw
	}

	tw := tar.NewWriter(w)
	defer tw.Close()

	for _, src := range sources {
		if err := addPath(tw, src, opts); err != nil {
			return err
		}
	}
	return nil
}

func addPath(tw *tar.Writer, src string, opts CreateOptions) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Check exclusions
		for _, pat := range opts.Excludes {
			matched, _ := filepath.Match(pat, filepath.Base(path))
			if matched {
				if info.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
		}

		var link string
		if info.Mode()&os.ModeSymlink != 0 {
			if opts.Dereference {
				info, err = os.Stat(path)
				if err != nil {
					return err
				}
			} else {
				link, err = os.Readlink(path)
				if err != nil {
					return err
				}
			}
		}

		hdr, err := tar.FileInfoHeader(info, link)
		if err != nil {
			return fmt.Errorf("header for %s: %w", path, err)
		}
		hdr.Name = filepath.ToSlash(path)

		if err := tw.WriteHeader(hdr); err != nil {
			return fmt.Errorf("write header: %w", err)
		}

		if opts.Verbose {
			fmt.Println(" +", hdr.Name)
		}

		if !info.Mode().IsRegular() {
			return nil
		}

		f, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("open %s: %w", path, err)
		}
		defer f.Close()

		n, err := io.Copy(tw, f)
		if err != nil {
			return fmt.Errorf("copy %s: %w", path, err)
		}

		if opts.Progress != nil {
			opts.Progress(path, n)
		}
		return nil
	})
}

// Extract unpacks a tar archive (optionally gzip-compressed) to dest.
func Extract(src string, opts ExtractOptions) error {
	f, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("open archive: %w", err)
	}
	defer f.Close()

	var r io.Reader = f

	if isGzipped(src) {
		gr, err := gzip.NewReader(f)
		if err != nil {
			return fmt.Errorf("gzip reader: %w", err)
		}
		defer gr.Close()
		r = gr
	}

	dest := opts.Dest
	if dest == "" {
		dest = "."
	}

	if err := os.MkdirAll(dest, 0755); err != nil {
		return fmt.Errorf("create dest dir: %w", err)
	}

	tr := tar.NewReader(r)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("read entry: %w", err)
		}

		name := hdr.Name
		if opts.StripComponents > 0 {
			parts := strings.SplitN(filepath.ToSlash(name), "/", opts.StripComponents+1)
			if len(parts) <= opts.StripComponents {
				continue
			}
			name = parts[opts.StripComponents]
		}

		target := filepath.Join(dest, filepath.FromSlash(name))

		// Prevent path traversal
		if !strings.HasPrefix(filepath.Clean(target), filepath.Clean(dest)) {
			return fmt.Errorf("path traversal detected: %s", hdr.Name)
		}

		if opts.Verbose {
			fmt.Println(" →", target)
		}

		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, hdr.FileInfo().Mode()); err != nil {
				return err
			}
		case tar.TypeReg, tar.TypeRegA:
			if !opts.Overwrite {
				if _, err := os.Stat(target); err == nil {
					fmt.Fprintf(os.Stderr, "  skip (exists): %s\n", target)
					continue
				}
			}
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				return err
			}
			if err := writeFile(target, tr, hdr.FileInfo().Mode()); err != nil {
				return err
			}
			if opts.Progress != nil {
				opts.Progress(target, hdr.Size)
			}
		case tar.TypeSymlink:
			os.Remove(target) // ignore error
			if err := os.Symlink(hdr.Linkname, target); err != nil {
				return err
			}
		case tar.TypeLink:
			linkTarget := filepath.Join(dest, filepath.FromSlash(hdr.Linkname))
			os.Remove(target)
			if err := os.Link(linkTarget, target); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeFile(path string, r io.Reader, mode os.FileMode) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(f, r)
	return err
}

// List returns all entries in a tar archive without extracting.
func List(src string) ([]Entry, error) {
	f, err := os.Open(src)
	if err != nil {
		return nil, fmt.Errorf("open archive: %w", err)
	}
	defer f.Close()

	var r io.Reader = f
	if isGzipped(src) {
		gr, err := gzip.NewReader(f)
		if err != nil {
			return nil, err
		}
		defer gr.Close()
		r = gr
	}

	tr := tar.NewReader(r)
	var entries []Entry
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		entries = append(entries, Entry{
			Name:     hdr.Name,
			Size:     hdr.Size,
			Mode:     hdr.FileInfo().Mode(),
			ModTime:  hdr.ModTime,
			IsDir:    hdr.Typeflag == tar.TypeDir,
			LinkName: hdr.Linkname,
			Typeflag: hdr.Typeflag,
		})
	}
	return entries, nil
}

// Info returns summary statistics about an archive.
type ArchiveInfo struct {
	Path           string
	Compressed     bool
	FileCount      int
	DirCount       int
	SymlinkCount   int
	TotalSize      int64
	CompressedSize int64
}

func Info(src string) (*ArchiveInfo, error) {
	stat, err := os.Stat(src)
	if err != nil {
		return nil, err
	}

	entries, err := List(src)
	if err != nil {
		return nil, err
	}

	info := &ArchiveInfo{
		Path:           src,
		Compressed:     isGzipped(src),
		CompressedSize: stat.Size(),
	}
	for _, e := range entries {
		switch {
		case e.IsDir:
			info.DirCount++
		case e.Typeflag == tar.TypeSymlink:
			info.SymlinkCount++
		default:
			info.FileCount++
			info.TotalSize += e.Size
		}
	}
	return info, nil
}

// Append adds files to an existing uncompressed tar archive.
// (Gzip archives cannot be appended to without full rewrite.)
func Append(archivePath string, sources []string, opts CreateOptions) error {
	if isGzipped(archivePath) {
		return fmt.Errorf("cannot append to a gzip-compressed archive; extract, modify, and re-create it")
	}

	f, err := os.OpenFile(archivePath, os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("open archive: %w", err)
	}
	defer f.Close()

	// Seek to end-of-archive (before the two zero blocks)
	if err := seekBeforeEOA(f); err != nil {
		return fmt.Errorf("seek to end of archive: %w", err)
	}

	tw := tar.NewWriter(f)
	defer tw.Close()

	for _, src := range sources {
		if err := addPath(tw, src, opts); err != nil {
			return err
		}
	}
	return nil
}

// seekBeforeEOA positions the file cursor before the end-of-archive sentinel.
func seekBeforeEOA(f *os.File) error {
	const blockSize = 512
	buf := make([]byte, blockSize)
	var lastNonZero int64

	for {
		pos, _ := f.Seek(0, io.SeekCurrent)
		_, err := io.ReadFull(f, buf)
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			break
		}
		if err != nil {
			return err
		}
		isZero := true
		for _, b := range buf {
			if b != 0 {
				isZero = false
				break
			}
		}
		if !isZero {
			lastNonZero = pos + blockSize
		}
	}
	_, err := f.Seek(lastNonZero, io.SeekStart)
	return err
}

// GzipCompress compresses src into dest using gzip.
func GzipCompress(src, dest string, level int, progress func(n int64)) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()

	gw, err := gzip.NewWriterLevel(out, level)
	if err != nil {
		return err
	}
	gw.Name = filepath.Base(src)
	defer gw.Close()

	buf := make([]byte, 32*1024)
	var total int64
	for {
		n, err := in.Read(buf)
		if n > 0 {
			if _, werr := gw.Write(buf[:n]); werr != nil {
				return werr
			}
			total += int64(n)
			if progress != nil {
				progress(total)
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// GzipDecompress decompresses a .gz file.
func GzipDecompress(src, dest string, progress func(n int64)) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	gr, err := gzip.NewReader(in)
	if err != nil {
		return fmt.Errorf("not a valid gzip file: %w", err)
	}
	defer gr.Close()

	// If dest is a directory, use the embedded filename
	if fi, err := os.Stat(dest); err == nil && fi.IsDir() {
		name := gr.Name
		if name == "" {
			name = strings.TrimSuffix(filepath.Base(src), ".gz")
		}
		dest = filepath.Join(dest, name)
	}

	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()

	buf := make([]byte, 32*1024)
	var total int64
	for {
		n, err := gr.Read(buf)
		if n > 0 {
			if _, werr := out.Write(buf[:n]); werr != nil {
				return werr
			}
			total += int64(n)
			if progress != nil {
				progress(total)
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// isGzipped returns true if the filename suggests gzip compression.
func isGzipped(path string) bool {
	lower := strings.ToLower(path)
	return strings.HasSuffix(lower, ".tar.gz") ||
		strings.HasSuffix(lower, ".tgz") ||
		strings.HasSuffix(lower, ".gz")
}
