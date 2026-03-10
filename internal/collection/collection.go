package collection

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Entry represents a script file or directory in the collection.
type Entry struct {
	Name     string
	Path     string // relative path from collection root (without .sh)
	IsDir    bool
	Children []*Entry
}

// Walk builds a tree of .sh scripts in the collection directory.
func Walk(root string) (*Entry, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, fmt.Errorf("collection path: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("collection path is not a directory: %s", root)
	}

	rootEntry := &Entry{
		Name:  filepath.Base(root),
		Path:  "",
		IsDir: true,
	}

	err = walkDir(root, root, rootEntry)
	if err != nil {
		return nil, err
	}

	return rootEntry, nil
}

func walkDir(base, dir string, parent *Entry) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}

		fullPath := filepath.Join(dir, e.Name())
		relPath, _ := filepath.Rel(base, fullPath)

		if e.IsDir() {
			dirEntry := &Entry{
				Name:  e.Name(),
				Path:  relPath,
				IsDir: true,
			}
			if err := walkDir(base, fullPath, dirEntry); err != nil {
				return err
			}
			if len(dirEntry.Children) > 0 {
				parent.Children = append(parent.Children, dirEntry)
			}
		} else if strings.HasSuffix(e.Name(), ".sh") {
			scriptPath := strings.TrimSuffix(relPath, ".sh")
			parent.Children = append(parent.Children, &Entry{
				Name:  strings.TrimSuffix(e.Name(), ".sh"),
				Path:  scriptPath,
				IsDir: false,
			})
		}
	}

	return nil
}

// Flatten returns all script paths (without .sh) in sorted order.
func Flatten(root *Entry) []string {
	var paths []string
	flatten(root, &paths)
	sort.Strings(paths)
	return paths
}

func flatten(entry *Entry, paths *[]string) {
	if !entry.IsDir {
		*paths = append(*paths, entry.Path)
		return
	}
	for _, child := range entry.Children {
		flatten(child, paths)
	}
}

// ResolveScript converts an endpoint path to the actual .sh file path,
// with path traversal protection.
func ResolveScript(collectionRoot, endpoint string) (string, error) {
	if strings.Contains(endpoint, "..") {
		return "", fmt.Errorf("path traversal not allowed: %s", endpoint)
	}

	scriptPath := filepath.Join(collectionRoot, endpoint+".sh")

	absScript, err := filepath.Abs(scriptPath)
	if err != nil {
		return "", err
	}

	absRoot, err := filepath.Abs(collectionRoot)
	if err != nil {
		return "", err
	}

	if !strings.HasPrefix(absScript, absRoot+string(filepath.Separator)) {
		return "", fmt.Errorf("path escapes collection root: %s", endpoint)
	}

	if _, err := os.Stat(absScript); err != nil {
		return "", fmt.Errorf("endpoint not found: %s", endpoint)
	}

	return absScript, nil
}

// IsOrchestration checks whether a script file contains "cruddy run" calls,
// indicating it is a multi-step orchestration script rather than a single request.
func IsOrchestration(scriptPath string) bool {
	f, err := os.Open(scriptPath)
	if err != nil {
		return false
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for i := 0; scanner.Scan() && i < 50; i++ {
		if strings.Contains(scanner.Text(), "cruddy run") {
			return true
		}
	}
	return false
}
