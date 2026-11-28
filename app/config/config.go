// Package config reads Linkwy's settings: the defaults built into the program, each open to an LW_ variable.
package config

import (
	"bytes"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

//go:embed config.yaml
var defaults embed.FS

const (
	defaultsFile  = "config.yaml"
	envPrefix     = "LW"     // a variable is LW_ and the key, its dots as underscores: LW_DATA_DIR
	appFolder     = "Linkwy" // the desktop's folder inside the system's folder for applications' data
	serverDataDir = "/data"  // the volume a server keeps everything in
)

// Config is every setting Linkwy starts with.
type Config struct {
	Edition domain.Edition `mapstructure:"edition"`
	Data    DataConfig     `mapstructure:"data"`
}

// DataConfig says where Linkwy keeps its data.
type DataConfig struct {
	Dir string `mapstructure:"dir"`
}

// Load returns the settings: the built-in defaults, with every LW_ variable that is set laid over them.
// It fails on a value no edition of Linkwy can run with.
func Load() (Config, error) {
	content, err := defaults.ReadFile(defaultsFile)
	if err != nil {
		return Config{}, fmt.Errorf("reading the built-in settings: %w", err)
	}
	v := viper.New()
	v.SetConfigType("yaml")
	if err := v.ReadConfig(bytes.NewReader(content)); err != nil {
		return Config{}, fmt.Errorf("parsing the built-in settings: %w", err)
	}
	v.SetEnvPrefix(envPrefix)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	var c Config
	if err := v.Unmarshal(&c); err != nil {
		return Config{}, fmt.Errorf("reading the settings: %w", err)
	}
	if !c.Edition.IsValid() {
		return Config{}, fmt.Errorf("edition %q is not one of %s", c.Edition, strings.Join(c.Edition.Values(), ", "))
	}
	return c, nil
}

// DataDir returns the folder Linkwy keeps its data in: data.dir where it is set, else the edition's own — the
// system's folder for an application's data on the desktop, /data on a server.
func (c Config) DataDir() (string, error) {
	if c.Data.Dir != "" {
		dir, err := filepath.Abs(c.Data.Dir)
		if err != nil {
			return "", fmt.Errorf("resolving the data folder %q: %w", c.Data.Dir, err)
		}
		return dir, nil
	}
	if c.Edition == domain.EditionServer {
		return serverDataDir, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("finding the system's folder for application data: %w", err)
	}
	return filepath.Join(base, appFolder), nil
}
