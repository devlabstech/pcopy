package externaldrive

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

type Drive struct {
	Name       string
	Path       string
	FreeBytes  uint64
	TotalBytes uint64
}

func List() ([]Drive, error) {
	var drives []Drive
	switch runtime.GOOS {
	case "darwin":
		found, err := drivesUnder("/Volumes")
		if err != nil {
			return nil, err
		}
		drives = append(drives, found...)
	case "linux":
		user := os.Getenv("USER")
		roots := []string{"/mnt"}
		if user != "" {
			roots = append(roots, filepath.Join("/media", user), filepath.Join("/run/media", user))
		}
		for _, root := range roots {
			found, err := drivesUnder(root)
			if err != nil {
				return nil, err
			}
			drives = append(drives, found...)
		}
	case "windows":
		systemDrive := strings.ToUpper(os.Getenv("SystemDrive"))
		for letter := 'A'; letter <= 'Z'; letter++ {
			root := fmt.Sprintf("%c:\\", letter)
			if strings.EqualFold(strings.TrimSuffix(root, "\\"), systemDrive) {
				continue
			}
			if info, err := os.Stat(root); err == nil && info.IsDir() {
				free, total := diskSpace(root)
				drives = append(drives, Drive{Name: strings.TrimSuffix(root, "\\"), Path: root, FreeBytes: free, TotalBytes: total})
			}
		}
	default:
		return nil, fmt.Errorf("external drive discovery is not supported on %s", runtime.GOOS)
	}

	drives = unique(drives)
	sort.Slice(drives, func(i, j int) bool { return strings.ToLower(drives[i].Name) < strings.ToLower(drives[j].Name) })
	return drives, nil
}

func drivesUnder(root string) ([]Drive, error) {
	entries, err := os.ReadDir(root)
	if os.IsNotExist(err) || os.IsPermission(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan %s: %w", root, err)
	}
	rootInfo, _ := os.Stat(string(filepath.Separator))
	var drives []Drive
	for _, entry := range entries {
		path := filepath.Join(root, entry.Name())
		info, err := os.Stat(path)
		if err != nil || !info.IsDir() {
			continue
		}
		if rootInfo != nil && os.SameFile(rootInfo, info) {
			continue
		}
		free, total := diskSpace(path)
		drives = append(drives, Drive{Name: entry.Name(), Path: path, FreeBytes: free, TotalBytes: total})
	}
	return drives, nil
}

func unique(drives []Drive) []Drive {
	seen := make(map[string]bool)
	result := make([]Drive, 0, len(drives))
	for _, drive := range drives {
		key := strings.ToLower(filepath.Clean(drive.Path))
		if !seen[key] {
			seen[key] = true
			result = append(result, drive)
		}
	}
	return result
}
