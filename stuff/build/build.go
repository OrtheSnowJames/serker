package build

import (
	"fmt"
	"os"
	"serker/stuff/shared"
	"serker/stuff/ui"
)

// Job describes a detected build for a cloned repo.
type Job struct {
	Path string
	Kind shared.BuildType
	File string
}

// Detect inspects a cloned repo and figures out how to build it.
func Detect(package_absolute_path string) (Job, error) {
	files, err := os.ReadDir(package_absolute_path)
	if err != nil {
		return Job{}, fmt.Errorf("error while trying to read dir: %s", err)
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}
		name := file.Name()
		// cmake must be checked before make: "CMakeLists.txt" also contains "make".
		if shared.Contains_lower(name, shared.BuildTypeCMake.String()) {
			return Job{Path: package_absolute_path, Kind: shared.BuildTypeCMake, File: name}, nil
		} else if shared.Contains_lower(name, shared.BuildTypeZig.String()) {
			return Job{Path: package_absolute_path, Kind: shared.BuildTypeZig, File: name}, nil
		} else if shared.Contains_lower(name, shared.BuildTypeMake.String()) {
			return Job{Path: package_absolute_path, Kind: shared.BuildTypeMake, File: name}, nil
		}
	}

	return Job{}, fmt.Errorf("no build file detected (or build type not supported): %s", package_absolute_path)
}

// Compile builds the project in place. It only touches the cloned repo (its own
// build directory), so it is safe to run concurrently for different packages.
func (j Job) Compile(r ui.Reporter) error {
	switch j.Kind {
	case shared.BuildTypeCMake:
		if err := r.Step("Configuring (cmake -B build)", func() (string, error) {
			return shared.ExecDir(j.Path, "cmake", "-B", "build")
		}); err != nil {
			return err
		}
		return r.Step("Compiling (cmake --build build)", func() (string, error) {
			return shared.ExecDir(j.Path, "cmake", "--build", "build")
		})
	case shared.BuildTypeZig:
		return r.Step("Compiling (zig build)", func() (string, error) {
			return shared.ExecDir(j.Path, "zig", "build")
		})
	case shared.BuildTypeMake:
		return r.Step("Compiling (make)", func() (string, error) {
			return shared.ExecDir(j.Path, "make")
		})
	}
	return fmt.Errorf("unsupported build type")
}

// Install installs the build artifacts into prefix. Each package is installed
// into its own (staging) prefix so we can determine exactly which files it
// produced; the caller then copies those into the real install root.
func (j Job) Install(r ui.Reporter, prefix string) error {
	switch j.Kind {
	case shared.BuildTypeCMake:
		return r.Step("Installing (cmake --install)", func() (string, error) {
			return shared.ExecDir(j.Path, "cmake", "--install", "build", "--prefix", prefix)
		})
	case shared.BuildTypeZig:
		return r.Step("Installing (zig build install)", func() (string, error) {
			return shared.ExecDir(j.Path, "zig", "build", "install", "--prefix", prefix)
		})
	case shared.BuildTypeMake:
		return r.Step("Installing (make install)", func() (string, error) {
			return shared.ExecDir(j.Path, "make", "install", "prefix="+prefix)
		})
	}
	return fmt.Errorf("unsupported build type")
}
