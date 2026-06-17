package shared

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type BuildType int

const (
	BuildTypeUnknown BuildType = iota
	BuildTypeCMake
	BuildTypeMake
	BuildTypeZig
)

func (b BuildType) String() string {
	switch b {
	case BuildTypeCMake:
		return "cmake"
	case BuildTypeMake:
		return "make"
	case BuildTypeZig:
		return "zig"
	default:
		return "unknown"
	}
}

var chdir_stack []string

func Chdir_push(path string) {
	cwd, err := os.Getwd()
	if err != nil {
		panic(fmt.Errorf("chdir_push: %w", err))
	}
	chdir_stack = append(chdir_stack, cwd)
	if err := os.Chdir(path); err != nil {
		panic(fmt.Errorf("chdir_push: %w", err))
	}
}

func Contains_lower(slice string, item string) bool {
	return strings.Contains(strings.ToLower(slice), strings.ToLower(item))
}

func Chdir_pop() {
	if len(chdir_stack) == 0 {
		panic("chdir_pop: stack is empty")
	}
	prev := chdir_stack[len(chdir_stack)-1]
	chdir_stack = chdir_stack[:len(chdir_stack)-1]
	if err := os.Chdir(prev); err != nil {
		panic(fmt.Errorf("chdir_pop: %w", err))
	}
}

func Exec(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// ExecDir runs a command in the given working directory. Unlike os.Chdir, this
// is safe to use concurrently because the directory is scoped to the command.
func ExecDir(dir, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func ParentDir(path string) string {
	i := strings.LastIndex(path, "/")
	if i == -1 {
		return "."
	}
	return path[:i]
}

// function that walks a directory and returns a list of all files
func WalkDir(path string) []string {
	// A missing directory simply means there are no files yet (e.g. on a fresh
	// install before anything has been fetched).
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil
	}

	var files []string
	err := filepath.WalkDir(path, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		panic(fmt.Errorf("walk_dir: %w", err))
	}
	return files
}

// CopyTree recursively copies every file under src into dst, preserving the
// relative directory structure and file modes. It returns the list of files
// created under dst.
func CopyTree(src, dst string) ([]string, error) {
	var copied []string
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		if err := copyFile(p, target); err != nil {
			return err
		}
		copied = append(copied, target)
		return nil
	})
	return copied, err
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	info, err := in.Stat()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode())
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

// function that returns the unique elements in a that are not in b
func Unique(a, b []string) []string {
	bSet := make(map[string]struct{})

	for _, x := range b {
		bSet[x] = struct{}{}
	}

	var result []string

	for _, x := range a {
		if _, exists := bSet[x]; !exists {
			result = append(result, x)
		}
	}

	return result
}
