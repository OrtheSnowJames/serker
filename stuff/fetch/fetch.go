package fetch

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"serker/stuff/build"
	"serker/stuff/config"
	"serker/stuff/shared"
	"serker/stuff/ui"
	"sync"
)

// clone_repo_to_tmp clones git_path (e.g. "raysan5/raylib") into a temp
// directory and returns the absolute path to the cloned repo.
func clone_repo_to_tmp(git_path string, r ui.Reporter) (string, error) {
	tmp_dir := os.TempDir()

	// Clone into an explicit destination so the returned path always matches
	// what git actually created. (git clone derives the directory name from the
	// last path segment, not the full "user/repo" path.)
	dest := filepath.Join(tmp_dir, "serker", git_path)

	// Start from a clean slate in case a previous run left files behind.
	if err := os.RemoveAll(dest); err != nil {
		return "", fmt.Errorf("failed to clean temp dir: %s", err)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return "", fmt.Errorf("failed to create temp dir: %s", err)
	}

	repoURL := "https://github.com/" + git_path
	if err := r.Clone(git_path, repoURL, dest); err != nil {
		return "", fmt.Errorf("failed to clone repo: %s", err)
	}

	return dest, nil
}

// fetchOne runs the full fetch pipeline for a single package using the given
// reporter. It returns an error instead of exiting so callers can decide how to
// handle failures (e.g. continue fetching the rest).
func fetchOne(path string, r ui.Reporter) error {
	if path == "" {
		return fmt.Errorf("no package specified")
	}

	r.Info("Fetching " + path)

	// make sure package exists on github
	if err := r.Step("Checking github for "+path, func() (string, error) {
		resp, err := http.Get("https://github.com/" + path)
		if err != nil {
			return "", fmt.Errorf("failed to reach github: %s", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return "", fmt.Errorf("package not found: %s", path)
		}
		return "", nil
	}); err != nil {
		return err
	}

	// clone repo to tmp dir
	cloned_path, err := clone_repo_to_tmp(path, r)
	if err != nil {
		return err
	}
	defer os.RemoveAll(cloned_path)

	// figure out how to build, then compile (safe to run in parallel)
	job, err := build.Detect(cloned_path)
	if err != nil {
		r.Fail("Build failed", err)
		return err
	}
	r.Info(fmt.Sprintf("Detected %s project (%s)", job.Kind, job.File))

	if err := job.Compile(r); err != nil {
		r.Fail("Build failed", err)
		return err
	}

	// Install into a per-package staging prefix so we know exactly which files
	// this package produces, then copy them into the real install root and
	// record them. This is correct for re-fetches and for concurrent fetches
	// (no shared before/after snapshot to race on).
	staging := filepath.Join(os.TempDir(), "serker-stage", path)
	if err := os.RemoveAll(staging); err != nil {
		r.Fail("Install failed", err)
		return err
	}
	if err := os.MkdirAll(staging, 0755); err != nil {
		r.Fail("Install failed", err)
		return err
	}
	defer os.RemoveAll(staging)

	if err := job.Install(r, staging); err != nil {
		r.Fail("Install failed", err)
		return err
	}

	// If this package is already installed, remove the old version first so a
	// re-fetch is a clean reinstall. We only do this now (after a successful
	// build) so a failed re-fetch can't wipe a working install.
	if _, ok := config.GetPackage(path); ok {
		r.Info("Already installed; removing old version")
		config.RemovePackage(path)
	}

	install_root := shared.ParentDir(config.BinDir())
	installed_files, err := shared.CopyTree(staging, install_root)
	if err != nil {
		r.Fail("Install failed", err)
		return err
	}

	config.AddPackage(path, installed_files)

	r.Complete("Fetched "+path, installed_files)
	return nil
}

// Fetch fetches a single package with rich, animated output.
func Fetch(path string) {
	if path == "" {
		fmt.Println("fatal: no package specified!")
		fmt.Println("usage: serker fetch <user>/<repo> [<user>/<repo> ...]")
		os.Exit(1)
	}

	if err := fetchOne(path, ui.AnimatedReporter{}); err != nil {
		os.Exit(1)
	}

	// Remind the user to put the install directories on their environment paths.
	ui.EnvPathHint()
}

// FetchMany fetches several packages concurrently. With a single package it
// falls back to the animated single-package experience.
func FetchMany(paths []string) {
	if len(paths) == 0 {
		fmt.Println("fatal: no package specified!")
		fmt.Println("usage: serker fetch <user>/<repo> [<user>/<repo> ...]")
		os.Exit(1)
	}
	if len(paths) == 1 {
		Fetch(paths[0])
		return
	}

	ui.Info(fmt.Sprintf("Fetching %d packages...", len(paths)))

	var wg sync.WaitGroup
	var mu sync.Mutex
	var failed []string

	for _, path := range paths {
		wg.Add(1)
		go func(path string) {
			defer wg.Done()
			if err := fetchOne(path, ui.NewPrefixReporter(path)); err != nil {
				mu.Lock()
				failed = append(failed, path)
				mu.Unlock()
			}
		}(path)
	}
	wg.Wait()

	if len(failed) > 0 {
		ui.Warn(fmt.Sprintf("%d package(s) failed to fetch:", len(failed)), failed)
	}

	// Remind the user to put the install directories on their environment paths.
	ui.EnvPathHint()

	if len(failed) > 0 {
		os.Exit(1)
	}
}
