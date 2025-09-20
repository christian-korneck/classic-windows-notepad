package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <executable> [args...]\n", os.Args[0])
		os.Exit(1)
	}

	executablePath := os.Args[1]
	args := os.Args[2:]

	uncPath, err := convertToUNC(executablePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error converting path: %v\n", err)
		os.Exit(1)
	}

	cmd := exec.Command(uncPath, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		os.Exit(1)
	}
}

func convertToUNC(path string) (string, error) {
	path = strings.TrimSpace(path)
	path = strings.Trim(path, `"`)
	path = strings.ReplaceAll(path, "/", "\\")

	// Already UNC
	if strings.HasPrefix(path, `\\?\UNC\localhost\`) {
		return path, nil
	}

	// Network UNC
	if strings.HasPrefix(path, `\\`) {
		return fmt.Sprintf(`\\?\UNC\localhost\%s`, strings.TrimPrefix(path, `\\`)), nil
	}

	// Absolute Windows path
	if len(path) >= 2 && path[1] == ':' {
		drive := strings.ToUpper(string(path[0]))
		pathWithoutDrive := path[2:]
		if pathWithoutDrive == "" {
			pathWithoutDrive = "\\"
		}
		return fmt.Sprintf(`\\?\UNC\localhost\%s$%s`, drive, pathWithoutDrive), nil
	}

	// Relative path or bare filename - resolve it
	resolvedPath, err := resolveExecutablePath(path)
	if err != nil {
		return "", err
	}

	if len(resolvedPath) >= 2 && resolvedPath[1] == ':' {
		drive := strings.ToUpper(string(resolvedPath[0]))
		pathWithoutDrive := resolvedPath[2:]
		if pathWithoutDrive == "" {
			pathWithoutDrive = "\\"
		}
		return fmt.Sprintf(`\\?\UNC\localhost\%s$%s`, drive, pathWithoutDrive), nil
	}

	return "", fmt.Errorf("unsupported path format: %s", resolvedPath)
}

func resolveExecutablePath(path string) (string, error) {
	// If it contains path separators, treat as relative path
	if strings.Contains(path, "\\") || strings.Contains(path, "/") {
		cwd, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("failed to get current working directory: %w", err)
		}
		return filepath.Join(cwd, path), nil
	}

	// Bare filename - search in current directory first, then PATH
	extensions := []string{"", ".exe", ".com", ".bat", ".cmd"}

	// Check current directory first
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("failed to get current working directory: %w", err)
	}

	for _, ext := range extensions {
		fullPath := filepath.Join(cwd, path+ext)
		if fileExists(fullPath) {
			return fullPath, nil
		}
	}

	// Search in PATH
	pathEnv := os.Getenv("PATH")
	if pathEnv == "" {
		return "", fmt.Errorf("executable %s not found and PATH is empty", path)
	}

	pathSeparator := ";"
	if os.PathSeparator == '/' {
		pathSeparator = ":"
	}

	for _, dir := range strings.Split(pathEnv, pathSeparator) {
		if dir == "" {
			continue
		}
		for _, ext := range extensions {
			fullPath := filepath.Join(dir, path+ext)
			if fileExists(fullPath) {
				absPath, err := filepath.Abs(fullPath)
				if err != nil {
					continue
				}
				return absPath, nil
			}
		}
	}

	return "", fmt.Errorf("executable %s not found in current directory or PATH", path)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func isWindowsAbsolutePath(path string) bool {
	return len(path) >= 2 && path[1] == ':'
}

func quoteArg(arg string) string {
	if arg == "" {
		return `""`
	}

	needsQuoting := strings.ContainsAny(arg, " \t\n\r")
	if !needsQuoting {
		return arg
	}

	result := `"`
	for i := 0; i < len(arg); i++ {
		if arg[i] == '"' {
			result += `\"`
		} else {
			result += string(arg[i])
		}
	}
	result += `"`
	return result
}

func quoteArgs(args []string) []string {
	quoted := make([]string, len(args))
	for i, arg := range args {
		quoted[i] = quoteArg(arg)
	}
	return quoted
}