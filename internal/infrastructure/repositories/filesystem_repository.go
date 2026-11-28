package repositories

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mozaru/mede-cli/internal/shared"
)

type FileSystemRepository struct {
	allowedRoot string
}

func NewFileSystemRepository(allowedRoot string) *FileSystemRepository {
	return &FileSystemRepository{allowedRoot: allowedRoot}
}

func (r *FileSystemRepository) resolvePath(p string) (string, error) {
	if err := shared.AssertNoNullByte(p); err != nil {
		return "", err
	}
	if r.allowedRoot != "" {
		if err := shared.AssertPathWithin(r.allowedRoot, p, "file path"); err != nil {
			return "", err
		}
		if filepath.IsAbs(p) {
			return filepath.Clean(p), nil
		}
		return filepath.Join(r.allowedRoot, p), nil
	}
	return filepath.Clean(p), nil
}

func (r *FileSystemRepository) Exists(p string) bool {
	resolved, err := r.resolvePath(p)
	if err != nil {
		return false
	}
	_, err = os.Stat(resolved)
	return err == nil
}

func (r *FileSystemRepository) ReadFile(p string) (string, error) {
	resolved, err := r.resolvePath(p)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(resolved)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (r *FileSystemRepository) WriteFile(p string, content string) error {
	resolved, err := r.resolvePath(p)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(resolved), 0o755); err != nil {
		return err
	}
	return os.WriteFile(resolved, []byte(content), 0o644)
}

func (r *FileSystemRepository) DeleteFile(p string) error {
	resolved, err := r.resolvePath(p)
	if err != nil {
		return err
	}
	err = os.Remove(resolved)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func (r *FileSystemRepository) ListFiles(dirPath string, extensions []string) ([]string, error) {
	resolved, err := r.resolvePath(dirPath)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(resolved); os.IsNotExist(err) {
		return []string{}, nil
	}

	extMap := make(map[string]bool)
	for _, e := range extensions {
		extMap[strings.ToLower(e)] = true
	}

	var files []string
	err = filepath.WalkDir(resolved, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		if len(extMap) > 0 && !extMap[strings.ToLower(filepath.Ext(d.Name()))] {
			return nil
		}
		files = append(files, path)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	return files, nil
}

func (r *FileSystemRepository) CombinePath(parts ...string) string {
	return filepath.ToSlash(filepath.Join(parts...))
}

func (r *FileSystemRepository) Basename(p string) string {
	return filepath.Base(p)
}
