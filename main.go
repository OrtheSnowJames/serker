package main

// serker is a package manager
// gets packages from github
// ex: serker fetch raysan5/raylib
// supports cmake, build.zig, make
// full list of commands:
// fetch: fetches a package from github
// trash: removes a package
// list: lists all packages

import (
	"fmt"
	"os"
	"os/exec"
	"serker/stuff/args"
	"serker/stuff/clean"
	"serker/stuff/config"
	"serker/stuff/fetch"
	"serker/stuff/remove"
	"serker/stuff/ui"
)

func main() {
	ensure_deps()
	arg_list := os.Args
	if len(arg_list) < 2 {
		fmt.Println("fatal: no command specified!")
		fmt.Println("use `serker help` for a list of commands")
		os.Exit(1)
	}

	parsed := args.Parse_args(arg_list[1:])
	if parsed.AppMode == args.ModeFetch {
		fetch.FetchMany(parsed.PackageNames)
	} else if parsed.AppMode == args.ModeList {
		packages := config.GetAllPackages()
		if len(packages) == 0 {
			fmt.Println("no packages installed")
			fmt.Println("try `serker fetch <package>` to install a package")
			os.Exit(0)
		}
		for name, _ := range packages {
			fmt.Printf("%s\n", name)
		}
		ui.EnvPathHint()
	} else if parsed.AppMode == args.ModeTrash {
		if len(parsed.PackageNames) == 0 {
			fmt.Println("fatal: no package specified!")
			fmt.Println("usage: serker remove <user>/<repo> [<user>/<repo> ...]")
			os.Exit(1)
		}
		for _, name := range parsed.PackageNames {
			remove.Remove(name)
		}
	} else if parsed.AppMode == args.ModeHelp {
		help()
	} else if parsed.AppMode == args.ModeEnv {
		ui.Env()
	} else if parsed.AppMode == args.ModeClean {
		clean.Clean_tmp()
	} else {
		fmt.Println("fatal: unknown command!")
		os.Exit(1)
	}

}

func ensure_deps() {
	// find cmake
	_, err := exec.LookPath("cmake")
	if err != nil {
		fmt.Println("fatal: cmake not found!")
		os.Exit(1)
	}

	// find zig
	_, err = exec.LookPath("zig")
	if err != nil {
		fmt.Println("fatal: zig not found!")
		os.Exit(1)
	}

	// find make
	_, err = exec.LookPath("make")
	if err != nil {
		fmt.Println("fatal: make not found!")
		os.Exit(1)
	}

	// find git
	_, err = exec.LookPath("git")
	if err != nil {
		fmt.Println("fatal: git not found!")
		os.Exit(1)
	}
}

func help() {
	fmt.Println("usage: serker <command> [args]")
	fmt.Println("commands:")
	fmt.Println("  fetch <repo>...: fetches one or more packages from github (concurrently)")
	fmt.Println("  list: lists all packages")
	fmt.Println("  trash|remove <repo>...: removes one or more packages")
	fmt.Println("  env: prints required environment variables")
	fmt.Println("  clean: purges temporary files")
	os.Exit(0)
}
