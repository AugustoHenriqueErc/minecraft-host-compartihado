package filesystem

import (
	"errors"
	"os"
	"runtime"
)

// SyncDir confirma no disco as entradas criadas ou renomeadas na pasta.
// O Windows nega essa operação em uma pasta aberta para leitura. Nele, a
// garantia se limita à sincronização de cada arquivo antes da renomeação.
func SyncDir(dir string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	return errors.Join(d.Sync(), d.Close())
}
