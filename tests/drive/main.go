// Comando local de preparação do ensaio M2B. Não executa transferências.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/keyring"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/rclone"
	"github.com/google/uuid"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	home, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	base := filepath.Join(home, "minehost")
	dir := filepath.Join(base, "m2b", "minehost-augusto")
	root := filepath.Join(dir, "bin")
	installer, err := rclone.NewInstaller(root)
	if err != nil {
		return err
	}
	fmt.Println("Verificando rclone privado", rclone.Version)
	if _, err = installer.Ensure(ctx, nil); err != nil {
		return err
	}
	if len(os.Args) == 2 && os.Args[1] == "install" {
		return nil
	}
	folder := os.Getenv("MINEHOST_TEST_FOLDER_ID")
	if folder == "" {
		return errors.New("defina MINEHOST_TEST_FOLDER_ID com o ID da pasta descartável")
	}
	id, err := installation(filepath.Join(dir, "installation.id"))
	if err != nil {
		return err
	}
	path := filepath.Join(dir, uuid.NewString()+".conf")
	config, err := rclone.NewConfig(path, id, keyring.NewRcloneStore())
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	clientID, err := rclone.NewClient(installer, config).AuthorizePair(ctx, filepath.Join(base, "credentials", "google-oauth.json"), "minehost-augusto", folder, func(name string) {
		fmt.Println("Autorize", name, "no navegador. Escolha uma conta diferente para cada remoto.")
	})
	if err != nil {
		return err
	}
	fmt.Println("Contas distintas e permissões da pasta conferidas. Copie as variáveis para a sessão do terminal:")
	for _, v := range [][2]string{{"RCLONE_ROOT", root}, {"RCLONE_CONFIG", path}, {"INSTALLATION_ID", id}, {"CLIENT_ID", clientID}, {"REMOTE_A", "m2ba"}, {"REMOTE_B", "m2bb"}, {"FOLDER_ID", folder}} {
		if runtime.GOOS == "windows" {
			fmt.Printf("$env:MINEHOST_TEST_%s = '%s'\n", v[0], strings.ReplaceAll(v[1], "'", "''"))
		} else {
			fmt.Printf("export MINEHOST_TEST_%s='%s'\n", v[0], strings.ReplaceAll(v[1], "'", "'\\''"))
		}
	}
	return nil
}

func installation(path string) (string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		id := uuid.NewString()
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return "", err
		}
		_, err = f.WriteString(id)
		return id, errors.Join(err, f.Close())
	}
	if err != nil {
		return "", err
	}
	id, err := uuid.ParseBytes(data)
	if err != nil || id.String() != string(data) {
		return "", errors.New("UUID da instalação M2B inválido")
	}
	return id.String(), nil
}
