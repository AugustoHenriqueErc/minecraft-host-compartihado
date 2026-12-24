// Package disk mede o espaço livre dos volumes usados pelo Minehost.
package disk

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
)

// Measure consulta o volume de path. Se a pasta ainda não existir, usa o
// ancestral existente mais próximo, onde ela seria criada.
func Measure(path string, now func() time.Time) (storage.DiskReading, error) {
	dir, err := existing(path)
	if err != nil {
		return storage.DiskReading{}, errors.Join(storage.ErrMeasure, err)
	}
	// O horário anterior à consulta nunca faz a medição parecer mais recente.
	at := now()
	volume, free, err := measure(dir)
	if err != nil {
		return storage.DiskReading{}, errors.Join(storage.ErrMeasure, err)
	}
	return storage.DiskReading{Volume: volume, Free: clamp(free), ObservedAt: at}, nil
}

func existing(path string) (string, error) {
	if path == "" {
		return "", errors.New("caminho vazio")
	}
	dir, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	for {
		// Stat segue links, pois o espaço usado é o do destino.
		info, err := os.Stat(dir)
		if err == nil && info.IsDir() {
			return dir, nil
		}
		if err == nil {
			return "", fmt.Errorf("%q não é uma pasta", dir)
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
		// Um link quebrado não indica onde os dados seriam gravados.
		if _, err = os.Lstat(dir); err == nil {
			return "", fmt.Errorf("%q aponta para um destino ausente", dir)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fs.ErrNotExist
		}
		dir = parent
	}
}

func clamp(v uint64) int64 { return int64(min(v, math.MaxInt64)) }
