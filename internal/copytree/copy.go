package copytree

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type Options struct {
	DryRun      bool
	Verbose     bool
	Overwrite   bool
	UseDefaults bool
	IgnoreFile  string
	Excludes    []string
	Output      io.Writer
	Progress    func(Progress)
}

type Stats struct {
	Files       int
	Directories int
	Skipped     int
	Bytes       int64
}

type Progress struct {
	Current    string
	Files      int
	TotalFiles int
	Bytes      int64
	TotalBytes int64
	Skipped    int
}

func Copy(source, destination string, options Options) (Stats, error) {
	var stats Stats
	if options.Output == nil {
		options.Output = io.Discard
	}
	sourceAbs, err := filepath.Abs(source)
	if err != nil {
		return stats, fmt.Errorf("resolve source: %w", err)
	}
	destinationAbs, err := filepath.Abs(destination)
	if err != nil {
		return stats, fmt.Errorf("resolve destination: %w", err)
	}
	info, err := os.Stat(sourceAbs)
	if err != nil {
		return stats, fmt.Errorf("source: %w", err)
	}
	if !info.IsDir() {
		return stats, errors.New("source must be a directory")
	}
	if sameOrDescendant(sourceAbs, destinationAbs) {
		return stats, errors.New("destination must not be inside source")
	}

	patterns := append([]string(nil), options.Excludes...)
	if options.UseDefaults {
		patterns = append(defaultPatterns, patterns...)
	}
	if options.IgnoreFile != "" {
		ignorePath := filepath.Join(sourceAbs, options.IgnoreFile)
		file, openErr := os.Open(ignorePath)
		if openErr == nil {
			defer file.Close()
			fromFile, readErr := patternsFromReader(file)
			if readErr != nil {
				return stats, readErr
			}
			patterns = append(patterns, fromFile...)
		} else if !errors.Is(openErr, os.ErrNotExist) {
			return stats, fmt.Errorf("open ignore file: %w", openErr)
		}
	}
	matcher, err := newMatcher(patterns)
	if err != nil {
		return stats, err
	}
	totalFiles, totalBytes := 0, int64(0)
	processedFiles, processedBytes := 0, int64(0)
	if options.Progress != nil {
		totalFiles, totalBytes, err = measure(sourceAbs, matcher)
		if err != nil {
			return stats, fmt.Errorf("measure source: %w", err)
		}
		options.Progress(Progress{TotalFiles: totalFiles, TotalBytes: totalBytes})
	}
	report := func(current string) {
		if options.Progress != nil {
			options.Progress(Progress{
				Current: current, Files: processedFiles, TotalFiles: totalFiles,
				Bytes: processedBytes, TotalBytes: totalBytes, Skipped: stats.Skipped,
			})
		}
	}

	err = filepath.WalkDir(sourceAbs, func(sourcePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if sourcePath == sourceAbs {
			return nil
		}
		relative, relErr := filepath.Rel(sourceAbs, sourcePath)
		if relErr != nil {
			return relErr
		}
		if matcher.ignored(relative, entry.IsDir()) {
			stats.Skipped++
			logPath(options, "skip", relative)
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		targetPath := filepath.Join(destinationAbs, relative)
		if entry.IsDir() {
			stats.Directories++
			logPath(options, "dir ", relative)
			if options.DryRun {
				return nil
			}
			entryInfo, infoErr := entry.Info()
			if infoErr != nil {
				return infoErr
			}
			return os.MkdirAll(targetPath, entryInfo.Mode().Perm())
		}

		entryInfo, infoErr := entry.Info()
		if infoErr != nil {
			return infoErr
		}
		if entry.Type()&os.ModeSymlink != 0 {
			stats.Files++
			logPath(options, "link", relative)
			if options.DryRun {
				processedFiles++
				report(relative)
				return nil
			}
			if err := copySymlink(sourcePath, targetPath, options.Overwrite); err != nil {
				return err
			}
			processedFiles++
			report(relative)
			return nil
		}
		if !entryInfo.Mode().IsRegular() {
			stats.Skipped++
			logPath(options, "skip", relative)
			return nil
		}
		if !options.Overwrite {
			if _, statErr := os.Lstat(targetPath); statErr == nil {
				stats.Skipped++
				logPath(options, "exists", relative)
				processedFiles++
				processedBytes += entryInfo.Size()
				report(relative)
				return nil
			} else if !errors.Is(statErr, os.ErrNotExist) {
				return statErr
			}
		}
		stats.Files++
		stats.Bytes += entryInfo.Size()
		logPath(options, "file", relative)
		if options.DryRun {
			processedFiles++
			processedBytes += entryInfo.Size()
			report(relative)
			return nil
		}
		if err := copyFile(sourcePath, targetPath, entryInfo.Mode(), options.Overwrite); err != nil {
			return err
		}
		processedFiles++
		processedBytes += entryInfo.Size()
		report(relative)
		return nil
	})
	if err != nil {
		return stats, fmt.Errorf("copy: %w", err)
	}
	return stats, nil
}

func measure(source string, matcher *matcher) (int, int64, error) {
	files := 0
	var bytes int64
	err := filepath.WalkDir(source, func(current string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if current == source {
			return nil
		}
		relative, err := filepath.Rel(source, current)
		if err != nil {
			return err
		}
		if matcher.ignored(relative, entry.IsDir()) {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Mode().IsRegular() || entry.Type()&os.ModeSymlink != 0 {
			files++
			if info.Mode().IsRegular() {
				bytes += info.Size()
			}
		}
		return nil
	})
	return files, bytes, err
}

func sameOrDescendant(parent, child string) bool {
	relative, err := filepath.Rel(parent, child)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func logPath(options Options, action, relative string) {
	if options.Verbose {
		fmt.Fprintf(options.Output, "%-6s %s\n", action, filepath.ToSlash(relative))
	}
}

func copyFile(source, destination string, mode fs.FileMode, overwrite bool) (returnErr error) {
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return err
	}
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()

	flags := os.O_CREATE | os.O_WRONLY
	if overwrite {
		flags |= os.O_TRUNC
	} else {
		flags |= os.O_EXCL
	}
	output, err := os.OpenFile(destination, flags, mode.Perm())
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := output.Close(); returnErr == nil {
			returnErr = closeErr
		}
	}()
	_, err = io.Copy(output, input)
	return err
}

func copySymlink(source, destination string, overwrite bool) error {
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return err
	}
	if overwrite {
		if err := os.Remove(destination); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	target, err := os.Readlink(source)
	if err != nil {
		return err
	}
	return os.Symlink(target, destination)
}
