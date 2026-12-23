// Package config lê preferências da instalação sem armazenar credenciais.
package config

import (
	"errors"
	"os"

	"github.com/pelletier/go-toml/v2"
)

// Logging contém os limites locais de rotação e limpeza.
type Logging struct {
	Level          string `toml:"level"`
	MaxFileSizeMB  int    `toml:"max_file_size_mb"`
	MaxTotalSizeMB int    `toml:"max_total_size_mb"`
	RetentionDays  int    `toml:"retention_days"`
	Compress       bool   `toml:"compress"`
}

// Config agrupa as seções de config.toml.
type Config struct {
	Logging Logging `toml:"logging"`
}

// Load aplica as preferências sobre os valores padrão da RF14.
func Load(path string) (Config, error) {
	c := Config{Logging: Logging{Level: "info", MaxFileSizeMB: 10, MaxTotalSizeMB: 200, RetentionDays: 14, Compress: true}}
	f, err := os.Open(path)
	if err != nil {
		return Config{}, err
	}
	defer f.Close()
	if err := toml.NewDecoder(f).Decode(&c); err != nil {
		return Config{}, err
	}
	l := c.Logging
	switch l.Level {
	case "debug", "info", "warn", "error":
	default:
		return Config{}, errors.New("nível de log inválido")
	}
	if l.MaxFileSizeMB < 1 || l.MaxTotalSizeMB < l.MaxFileSizeMB || l.RetentionDays < 1 {
		return Config{}, errors.New("limites de log inválidos")
	}
	return c, nil
}
