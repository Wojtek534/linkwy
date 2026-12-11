// Package config reads Linkwy's settings: the defaults built into the program, each open to an LW_ variable.
package config

import (
	"bytes"
	"embed"
	"fmt"
	"log/slog"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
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
	loopback      = "127.0.0.1"
	desktopPort   = 8455 // the port the browser extension looks for the desktop app on
	serverPort    = 8080
	maxPort       = 65535

	megabyte = 1 << 20
	// An import is stored on disk as it arrives, so its cap is the disk's to bear: up to 2 GB.
	maxImportMB = 2048
	// A theme's or an icon pack's archive is held in memory as it is read: 64 MB at most.
	maxAppearanceMB = 64
	// A host names a handful of proxies; more is a mistake in the setting.
	maxTrustedProxies = 16
)

// Config is every setting Linkwy starts with.
type Config struct {
	Metrics struct {
		Enabled bool `mapstructure:"enabled"`
	} `mapstructure:"metrics"`
	Edition domain.Edition `mapstructure:"edition"`
	Data    DataConfig     `mapstructure:"data"`
	HTTP    HTTPConfig     `mapstructure:"http"`
	Log     LogConfig      `mapstructure:"log"`
	Backup  BackupConfig   `mapstructure:"backup"`
	Upload  UploadConfig   `mapstructure:"upload"`
}

// BackupConfig holds the administrator’s server backup folder.
type BackupConfig struct {
	Dir string `mapstructure:"dir"`
}

// UploadConfig says how large a file Linkwy takes.
type UploadConfig struct {
	// ImportMB is the most megabytes a file to import may hold: a bookmarks file, a CSV, a Linkwy archive.
	ImportMB int `mapstructure:"import_mb"`
	// AppearanceMB is the most megabytes the archive of a theme or an icon pack may hold.
	AppearanceMB int `mapstructure:"appearance_mb"`
}

// ImportBytes returns the most bytes a file to import may hold.
func (c UploadConfig) ImportBytes() int64 {
	return int64(c.ImportMB) * megabyte
}

// AppearanceBytes returns the most bytes the archive of a theme or an icon pack may hold.
func (c UploadConfig) AppearanceBytes() int64 {
	return int64(c.AppearanceMB) * megabyte
}

// HTTPConfig says where Linkwy listens, and which proxies in front of a server it believes.
type HTTPConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
	// TrustedProxies is a comma-separated list of the addresses or CIDR ranges of the proxies a server takes
	// the sender's address from, in their X-Forwarded-For header. Empty believes no header.
	TrustedProxies string `mapstructure:"trusted_proxies"`
}

// Proxies returns the ranges http.trusted_proxies names, a single address as a range of one, and fails on an
// entry that names none or on more than 16. A desktop believes no proxy, whatever the setting holds.
func (c Config) Proxies() ([]netip.Prefix, error) {
	if c.Edition != domain.EditionServer || strings.TrimSpace(c.HTTP.TrustedProxies) == "" {
		return nil, nil
	}
	entries := strings.Split(c.HTTP.TrustedProxies, ",")
	if len(entries) > maxTrustedProxies {
		return nil, fmt.Errorf("http.trusted_proxies names %d proxies, more than %d", len(entries), maxTrustedProxies)
	}
	ranges := make([]netip.Prefix, 0, len(entries))
	for _, entry := range entries {
		entry = strings.TrimSpace(entry)
		prefix, err := netip.ParsePrefix(entry)
		if err != nil {
			addr, addrErr := netip.ParseAddr(entry)
			if addrErr != nil || addr.Zone() != "" {
				return nil, fmt.Errorf("http.trusted_proxies entry %q is no address or CIDR range", entry)
			}
			prefix = netip.PrefixFrom(addr, addr.BitLen())
		}
		ranges = append(ranges, prefix.Masked())
	}
	return ranges, nil
}

// LogConfig says how much Linkwy logs.
type LogConfig struct {
	Level string `mapstructure:"level"`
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
	if c.HTTP.Port < 0 || c.HTTP.Port > maxPort {
		return Config{}, fmt.Errorf("http.port %d is no port", c.HTTP.Port)
	}
	if _, err := c.LogLevel(); err != nil {
		return Config{}, err
	}
	if _, err := c.Proxies(); err != nil {
		return Config{}, err
	}
	if c.Upload.ImportMB < 1 || c.Upload.ImportMB > maxImportMB {
		return Config{}, fmt.Errorf("upload.import_mb %d is not between 1 and %d", c.Upload.ImportMB, maxImportMB)
	}
	if c.Upload.AppearanceMB < 1 || c.Upload.AppearanceMB > maxAppearanceMB {
		return Config{}, fmt.Errorf("upload.appearance_mb %d is not between 1 and %d", c.Upload.AppearanceMB, maxAppearanceMB)
	}
	return c, nil
}

// Port returns the port Linkwy listens on: the one that is set, else the edition's own.
func (c Config) Port() int {
	switch {
	case c.HTTP.Port != 0:
		return c.HTTP.Port
	case c.Edition == domain.EditionServer:
		return serverPort
	default:
		return desktopPort
	}
}

// Address returns the address Linkwy listens on. The desktop's is always the loopback address: it has no
// sign-in, so no setting may open it to another computer.
func (c Config) Address() string {
	host := loopback
	if c.Edition == domain.EditionServer {
		host = c.HTTP.Host
	}
	return net.JoinHostPort(host, strconv.Itoa(c.Port()))
}

// LogLevel returns the lowest level that is logged, and fails on a word that names none.
func (c Config) LogLevel() (slog.Level, error) {
	var level slog.Level
	if err := level.UnmarshalText([]byte(c.Log.Level)); err != nil {
		return level, fmt.Errorf("log.level %q is not one of debug, info, warn, error", c.Log.Level)
	}
	return level, nil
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
