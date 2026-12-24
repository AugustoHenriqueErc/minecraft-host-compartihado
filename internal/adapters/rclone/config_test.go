package rclone

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

var errLocked = errors.New("cofre bloqueado")

type vault struct {
	data  map[string]string
	fail  error
	saves int
}

func (v *vault) Load(_ context.Context, id string) (string, bool, error) {
	s, ok := v.data[id]
	return s, ok, v.fail
}

func (v *vault) Save(_ context.Context, id, s string) error {
	if v.fail != nil {
		return v.fail
	}
	v.saves++
	v.data[id] = s
	return nil
}

func newConfig(t *testing.T) (*Config, *vault) {
	t.Helper()
	v := &vault{data: map[string]string{}}
	c, err := NewConfig(filepath.Join(t.TempDir(), "configuração", "rclone.conf"), "pc", v)
	if err != nil {
		t.Fatal(err)
	}
	return c, v
}

func TestPrepareEncryptedConfig(t *testing.T) {
	c, v := newConfig(t)
	if _, err := c.password(t.Context()); !errors.Is(err, ErrConfigMissing) {
		t.Fatal(err)
	}
	if err := c.Prepare(t.Context()); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(c.path)
	if err != nil || !strings.Contains(string(before), encryptedHeader) || strings.Contains(string(before), v.data["pc"]) {
		t.Fatal(string(before), err)
	}
	if info, err := os.Stat(c.path); err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0600) {
		t.Fatal(info, err)
	}
	if len(v.data["pc"]) < 43 {
		t.Fatal("senha curta")
	}
	if err = c.Prepare(t.Context()); err != nil || v.saves != 1 {
		t.Fatal(v.saves, err)
	}
	if after, err := os.ReadFile(c.path); err != nil || string(after) != string(before) {
		t.Fatal("configuração substituída", err)
	}
	entries, err := os.ReadDir(filepath.Dir(c.path))
	if err != nil || len(entries) != 1 {
		t.Fatal(entries, err)
	}
}

func TestResumePreparationAfterCrash(t *testing.T) {
	c, v := newConfig(t)
	v.data["pc"] = "senha já guardada"
	if err := c.Prepare(t.Context()); err != nil || v.saves != 0 {
		t.Fatal(v.saves, err)
	}
	if got, err := c.password(t.Context()); err != nil || got != "senha já guardada" {
		t.Fatal(err)
	}
}

func TestCA55VaultFailurePreservesConfig(t *testing.T) {
	c, v := newConfig(t)
	v.fail = errLocked
	if err := c.Prepare(t.Context()); !errors.Is(err, errLocked) {
		t.Fatal(err)
	}
	if _, err := os.Stat(c.path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("gravou sem o cofre", err)
	}
	v.fail = nil
	if err := c.Prepare(t.Context()); err != nil {
		t.Fatal(err)
	}
	original, secret := mustRead(t, c.path), v.data["pc"]
	for name, tc := range map[string]struct {
		change func()
		want   error
	}{
		"bloqueado":     {func() { v.fail = errLocked }, errLocked},
		"senha ausente": {func() { delete(v.data, "pc") }, ErrPasswordMissing},
		"senha trocada": {func() { v.data["pc"] = "outra" }, ErrConfigUnreadable},
		"outro PC":      {func() { v.data = map[string]string{"outro": secret} }, ErrPasswordMissing},
	} {
		t.Run(name, func(t *testing.T) {
			v.data, v.fail = map[string]string{"pc": secret}, nil
			saves := v.saves
			tc.change()
			if err := c.Prepare(t.Context()); !errors.Is(err, tc.want) {
				t.Fatal(err)
			}
			if v.saves != saves || mustRead(t, c.path) != original {
				t.Fatal("cofre ou configuração alterados")
			}
		})
	}
	v.data, v.fail = map[string]string{"pc": secret}, nil
	if err := c.Prepare(t.Context()); err != nil {
		t.Fatal("não recuperou após o desbloqueio", err)
	}
}

func TestRefusePlaintextAndCorruption(t *testing.T) {
	for name, tc := range map[string]struct {
		content string
		want    error
	}{
		"texto puro":        {"[drive]\ntype = drive\ntoken = x\n", ErrPlaintext},
		"vazio":             {"", ErrPlaintext},
		"só comentários":    {"# nada\n;\n", ErrPlaintext},
		"cabeçalho tardio":  {"[drive]\n" + encryptedHeader + "\n", ErrPlaintext},
		"versão futura":     {"RCLONE_ENCRYPT_V1:\nAAAA", ErrConfigUnreadable},
		"base64 inválido":   {encryptedHeader + "\n%%%", ErrConfigUnreadable},
		"conteúdo truncado": {encryptedHeader + "\nAAAA", ErrConfigUnreadable},
	} {
		t.Run(name, func(t *testing.T) {
			c, v := newConfig(t)
			v.data["pc"] = "senha"
			if err := errors.Join(os.MkdirAll(filepath.Dir(c.path), 0700), os.WriteFile(c.path, []byte(tc.content), 0600)); err != nil {
				t.Fatal(err)
			}
			if err := c.Prepare(t.Context()); !errors.Is(err, tc.want) {
				t.Fatal(err)
			}
			if mustRead(t, c.path) != tc.content {
				t.Fatal("arquivo alterado")
			}
		})
	}
}

func TestCleanEnv(t *testing.T) {
	got := cleanEnv([]string{"PATH=x", "RCLONE_CONFIG=/fora", "rclone_config_pass=y", "_RCLONE_CONFIG_KEY_FILE=z", "HTTPS_PROXY=p", "MY_RCLONE_=k"})
	if want := []string{"PATH=x", "HTTPS_PROXY=p", "MY_RCLONE_=k"}; !slices.Equal(got, want) {
		t.Fatal(got)
	}
}

func TestRunRequiresVerifiedBinary(t *testing.T) {
	c, _ := newConfig(t)
	if err := c.Prepare(t.Context()); err != nil {
		t.Fatal(err)
	}
	i, _ := setup(t)
	if err := errors.Join(os.MkdirAll(filepath.Dir(i.Path()), 0700), os.WriteFile(i.Path(), []byte("adulterado"), 0700)); err != nil {
		t.Fatal(err)
	}
	if _, err := NewClient(i, c).Run(t.Context(), nil, "version"); !errors.Is(err, ErrIntegrity) {
		t.Fatal(err)
	}
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
