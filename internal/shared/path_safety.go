package shared

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

// AssertNoNullByte rejects paths containing NUL bytes, which terminate OS
// syscalls and are never valid in document paths.
func AssertNoNullByte(candidate string) error {
	if strings.ContainsRune(candidate, '\x00') {
		return fmt.Errorf("invalid path: contains a NUL byte")
	}
	return nil
}

// IsPathWithin returns true when candidate resolves to root itself or inside it.
func IsPathWithin(root, candidate string) bool {
	if strings.ContainsRune(root, '\x00') || strings.ContainsRune(candidate, '\x00') {
		return false
	}

	resolvedRoot, err := filepath.Abs(filepath.Clean(root))
	if err != nil {
		return false
	}

	var resolvedCandidate string
	if filepath.IsAbs(candidate) {
		resolvedCandidate = filepath.Clean(candidate)
	} else {
		resolvedCandidate, err = filepath.Abs(filepath.Join(resolvedRoot, candidate))
		if err != nil {
			return false
		}
	}

	if pathsEqual(resolvedRoot, resolvedCandidate) {
		return true
	}

	rootWithSep := resolvedRoot
	if !strings.HasSuffix(rootWithSep, string(filepath.Separator)) {
		rootWithSep += string(filepath.Separator)
	}

	if runtime.GOOS == "windows" {
		return strings.HasPrefix(strings.ToLower(resolvedCandidate), strings.ToLower(rootWithSep))
	}
	return strings.HasPrefix(resolvedCandidate, rootWithSep)
}

func pathsEqual(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// AssertPathWithin returns an error when candidate escapes root.
func AssertPathWithin(root, candidate, label string) error {
	if label == "" {
		label = "path"
	}
	if err := AssertNoNullByte(root); err != nil {
		return err
	}
	if err := AssertNoNullByte(candidate); err != nil {
		return err
	}
	if !IsPathWithin(root, candidate) {
		return fmt.Errorf("unsafe %s: %q resolves outside the allowed directory %q", label, candidate, root)
	}
	return nil
}
