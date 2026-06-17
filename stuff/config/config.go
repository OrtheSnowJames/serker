package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// packageListMu guards read-modify-write access to package_list.json so that
// concurrent fetches don't clobber each other's entries.
var packageListMu sync.Mutex

const defaultConfig = `{
	"install_dir": ""
}`

var Config_instance *Config

type Config struct {
	InstallDir string `json:"install_dir"` // where packages, cache, and bin are installed
}

type PackageItem struct {
	Files []string `json:"files"`
}

func SerkDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		panic(fmt.Errorf("SerkDir: %w", err))
	}

	return filepath.Join(home, ".serk")
}

func ConfigPath() string {
	return filepath.Join(SerkDir(), "config.json")
}

func LoadConfig() (*Config, error) {
	configPath := ConfigPath()
	if !FileExists(configPath) {
		// create the config file
		if err := os.MkdirAll(SerkDir(), 0755); err != nil {
			return nil, fmt.Errorf("LoadConfig: %w", err)
		}
		if err := os.WriteFile(configPath, []byte(defaultConfig), 0644); err != nil {
			return nil, fmt.Errorf("LoadConfig: %w", err)
		}
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("LoadConfig: %w", err)
	}

	if err := json.Unmarshal(data, &Config_instance); err != nil {
		return nil, fmt.Errorf("LoadConfig: %w", err)
	}

	Config_instance.InstallDir = filepath.Join(SerkDir(), "install")
	return Config_instance, nil
}

func FileExists(path string) bool {
	_, err := os.Stat(path)
	return !errors.Is(err, os.ErrNotExist)
}

func EnsureConfigLoaded() {
	if Config_instance == nil {
		if _, err := LoadConfig(); err != nil {
			panic(fmt.Errorf("error trying to ensure config: %s", err))
		}
	}

	// make sure the install directory exists
	if !FileExists(Config_instance.InstallDir) {
		if err := os.MkdirAll(Config_instance.InstallDir, 0755); err != nil {
			panic(fmt.Errorf("error trying to ensure config: %s", err))
		}
	}
}

// EnvSuggestion describes an environment variable that should contain a serker
// install directory (e.g. PATH should contain the bin dir).
type EnvSuggestion struct {
	Var string
	Dir string
}

// MissingEnvPaths returns the install directories that exist on disk but are
// not present in their corresponding environment variable.
func MissingEnvPaths() []EnvSuggestion {
	EnsureConfigLoaded()
	root := Config_instance.InstallDir

	candidates := []EnvSuggestion{
		{Var: "PATH", Dir: filepath.Join(root, "bin")},
		{Var: "PKG_CONFIG_PATH", Dir: filepath.Join(root, "lib", "pkgconfig")},
		{Var: "LIBRARY_PATH", Dir: filepath.Join(root, "lib")},
		{Var: "CPATH", Dir: filepath.Join(root, "include")},
	}

	var missing []EnvSuggestion
	for _, c := range candidates {
		// Only suggest directories that actually exist.
		if _, err := os.Stat(c.Dir); err != nil {
			continue
		}
		if !envContains(c.Var, c.Dir) {
			missing = append(missing, c)
		}
	}
	return missing
}

func envContains(varName, dir string) bool {
	val := os.Getenv(varName)
	if val == "" {
		return false
	}
	for _, p := range filepath.SplitList(val) {
		if p == dir {
			return true
		}
	}
	return false
}

func PackagesDir() string {
	EnsureConfigLoaded()
	return filepath.Join(Config_instance.InstallDir, "packages")
}

func CacheDir() string {
	EnsureConfigLoaded()
	return filepath.Join(Config_instance.InstallDir, "cache")
}

func BinDir() string {
	EnsureConfigLoaded()
	return filepath.Join(Config_instance.InstallDir, "bin")
}

func PackageListDir() string {
	EnsureConfigLoaded()
	return filepath.Join(Config_instance.InstallDir, "package_list.json")
}

func AddPackage(packageName string, files []string) {
	packageListMu.Lock()
	defer packageListMu.Unlock()

	packageList := make(map[string]PackageItem)
	if _, err := os.Stat(PackageListDir()); err == nil {
		data, _ := os.ReadFile(PackageListDir())
		_ = json.Unmarshal(data, &packageList)
	}

	packageList[packageName] = PackageItem{Files: files}

	data, _ := json.Marshal(packageList)
	_ = os.WriteFile(PackageListDir(), data, 0644)
}

func GetAllPackages() map[string]PackageItem {
	packageList := make(map[string]PackageItem)
	if _, err := os.Stat(PackageListDir()); err == nil {
		data, _ := os.ReadFile(PackageListDir())
		_ = json.Unmarshal(data, &packageList)
	}

	return packageList
}

func GetPackage(packageName string) (PackageItem, bool) {
	packageList := make(map[string]PackageItem)
	if _, err := os.Stat(PackageListDir()); err == nil {
		data, _ := os.ReadFile(PackageListDir())
		_ = json.Unmarshal(data, &packageList)
	}

	packageItem, ok := packageList[packageName]
	return packageItem, ok
}

// removes package and all it's contents (files)
func RemovePackage(packageName string) {
	packageListMu.Lock()
	defer packageListMu.Unlock()

	packageList := make(map[string]PackageItem)
	if _, err := os.Stat(PackageListDir()); err == nil {
		data, _ := os.ReadFile(PackageListDir())
		_ = json.Unmarshal(data, &packageList)
	}

	if packageItem, ok := packageList[packageName]; ok {
		for _, file := range packageItem.Files {
			_ = os.Remove(file)
		}
	}

	delete(packageList, packageName)

	data, _ := json.Marshal(packageList)
	_ = os.WriteFile(PackageListDir(), data, 0644)
}
