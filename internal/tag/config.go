package tag

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/bkenks/goot/internal/git"
	"github.com/caarlos0/svu/v3/pkg/svu"
	"github.com/spf13/viper"
)

// configNames are the config file names looked for, in order of precedence.
// Both kinds of file use svu's key names (v0, always, tag.prefix, ...).
var configNames = []string{
	".goot.yml", ".goot.yaml", "goot.yml", "goot.yaml",
	".svu.yml", ".svu.yaml", "svu.yml", "svu.yaml",
}

// config holds the svu options read from the config file.
type config struct {
	// all applies to every version computation.
	all []svu.Option
	// next applies only when deriving the version from the commit log,
	// mirroring the flags the svu CLI accepts on "next" alone.
	next []svu.Option
}

// findConfig returns the first config file found in dirs, or "" if none.
// Directories are searched in order, and only the first file found is used.
func findConfig(dirs ...string) string {
	for _, dir := range dirs {
		for _, name := range configNames {
			p := filepath.Join(dir, name)
			if info, err := os.Stat(p); err == nil && !info.IsDir() {
				return p
			}
		}
	}
	return ""
}

// loadConfig reads the config file from the current directory or, failing
// that, the repository root. No config file is not an error.
func loadConfig(ctx context.Context) (config, error) {
	dirs := []string{"."}
	if root, err := git.Root(ctx); err == nil {
		dirs = append(dirs, root)
	}
	path := findConfig(dirs...)
	if path == "" {
		return config{}, nil
	}

	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")
	if err := v.ReadInConfig(); err != nil {
		return config{}, fmt.Errorf("read config %s: %w", path, err)
	}

	var c config
	if v.IsSet("tag.prefix") {
		c.all = append(c.all, svu.WithPrefix(v.GetString("tag.prefix")))
	}
	if v.IsSet("tag.pattern") {
		c.all = append(c.all, svu.WithPattern(v.GetString("tag.pattern")))
	}
	if v.IsSet("tag.mode") {
		switch mode := v.GetString("tag.mode"); mode {
		case "all":
			c.all = append(c.all, svu.ForAllBranches())
		case "current":
			c.all = append(c.all, svu.ForCurrentBranch())
		default:
			return config{}, fmt.Errorf("config %s: invalid tag.mode %q: valid options are \"current\" and \"all\"", path, mode)
		}
	}
	if v.IsSet("prerelease") {
		c.all = append(c.all, svu.WithPreRelease(v.GetString("prerelease")))
	}
	if v.IsSet("metadata") {
		c.all = append(c.all, svu.WithMetadata(v.GetString("metadata")))
	}
	if v.GetBool("v0") {
		c.next = append(c.next, svu.KeepV0())
	}
	if v.GetBool("always") {
		c.next = append(c.next, svu.Always())
	}
	if dirs := v.GetStringSlice("log.directory"); len(dirs) > 0 {
		c.next = append(c.next, svu.WithDirectories(dirs...))
	}
	return c, nil
}
