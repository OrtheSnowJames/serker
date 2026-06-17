package args

import (
	"fmt"
	"os"
)

type Args struct {
	AppMode      Mode
	PackageNames []string
}

type Mode int

const (
	ModeFetch Mode = iota
	ModeTrash
	ModeList
	ModeHelp
	ModeUnknown
	ModeEnv
	ModeClean
)

func mode_from_string(s string) Mode {
	switch s {
	case "fetch":
		return ModeFetch
	case "trash", "remove", "rm":
		return ModeTrash
	case "list":
		return ModeList
	case "help":
		return ModeHelp
	case "env":
		return ModeEnv
	case "clean", "purge":
		return ModeClean
	default:
		return ModeUnknown
	}
}

func Parse_args(args []string) Args {
	if len(args) < 1 {
		fmt.Println("fatal: mode not specified!")
		fmt.Println("use help for usage information")
		os.Exit(1)
	}
	mode := mode_from_string(args[0])

	var packageNames []string
	if len(args) > 1 {
		packageNames = args[1:]
	}

	return Args{
		AppMode:      mode,
		PackageNames: packageNames,
	}
}
