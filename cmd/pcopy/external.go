package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/devlabs/pcopy/internal/externaldrive"
)

var discoverExternalDrives = externaldrive.List

func selectExternalDestination(source string, input io.Reader, output io.Writer) (string, error) {
	drives, err := discoverExternalDrives()
	if err != nil {
		return "", err
	}
	if len(drives) == 0 {
		return "", fmt.Errorf("no mounted external drives found")
	}

	fmt.Fprintln(output, "Available external drives:")
	for index, drive := range drives {
		space := "space unavailable"
		if drive.TotalBytes > 0 {
			space = fmt.Sprintf("%s free of %s", formatBytes(int64(drive.FreeBytes)), formatBytes(int64(drive.TotalBytes)))
		}
		fmt.Fprintf(output, "  %d. %s\n     %s  |  %s\n", index+1, drive.Name, drive.Path, space)
	}
	reader := bufio.NewReader(input)
	fmt.Fprintf(output, "Select drive [1-%d]: ", len(drives))
	selection, err := readLine(reader)
	if err != nil {
		return "", fmt.Errorf("read drive selection: %w", err)
	}
	index, err := strconv.Atoi(selection)
	if err != nil || index < 1 || index > len(drives) {
		return "", fmt.Errorf("invalid drive selection %q", selection)
	}
	drive := drives[index-1]

	defaultFolder := filepath.Base(filepath.Clean(source))
	if absolute, absErr := filepath.Abs(source); absErr == nil {
		defaultFolder = filepath.Base(absolute)
	}
	fmt.Fprintf(output, "Target folder on %s [%s]: ", drive.Name, defaultFolder)
	folder, err := readLine(reader)
	if err != nil {
		return "", fmt.Errorf("read target folder: %w", err)
	}
	if folder == "" {
		folder = defaultFolder
	}
	folder = filepath.Clean(folder)
	if filepath.IsAbs(folder) || folder == ".." || strings.HasPrefix(folder, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("target folder must stay within the selected drive")
	}
	destination := filepath.Join(drive.Path, folder)
	relative, err := filepath.Rel(drive.Path, destination)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("target folder must stay within the selected drive")
	}
	if err := verifyExistingPathWithinDrive(drive.Path, folder); err != nil {
		return "", err
	}
	fmt.Fprintf(output, "Destination: %s\n\n", destination)
	return destination, nil
}

func verifyExistingPathWithinDrive(drive, folder string) error {
	driveResolved, err := filepath.EvalSymlinks(drive)
	if err != nil {
		if !isPathMissing(err) {
			return fmt.Errorf("inspect selected drive: %w", err)
		}
		driveResolved = filepath.Clean(drive)
	}
	current := filepath.Clean(drive)
	for _, component := range strings.Split(folder, string(filepath.Separator)) {
		if component == "" || component == "." {
			continue
		}
		current = filepath.Join(current, component)
		resolved, resolveErr := filepath.EvalSymlinks(current)
		if resolveErr != nil {
			if isPathMissing(resolveErr) {
				return nil
			}
			return fmt.Errorf("inspect target folder: %w", resolveErr)
		}
		relative, relErr := filepath.Rel(driveResolved, resolved)
		if relErr != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return fmt.Errorf("target folder resolves outside the selected drive")
		}
	}
	return nil
}

func isPathMissing(err error) bool {
	return errors.Is(err, fs.ErrNotExist)
}

func readLine(reader *bufio.Reader) (string, error) {
	value, err := reader.ReadString('\n')
	if err != nil && len(value) == 0 {
		return "", err
	}
	return strings.TrimSpace(value), nil
}
