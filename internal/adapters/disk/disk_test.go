package disk

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
)

func TestMeasure(t *testing.T) {
	now := func() time.Time { return time.Unix(10, 0) }
	dir := t.TempDir()
	d, err := Measure(dir, now)
	if err != nil {
		t.Fatal(err)
	}
	if !d.Known() || d.Free == 0 || !d.ObservedAt.Equal(now()) {
		t.Fatalf("%+v", d)
	}
	t.Logf("volume %s com %.1f GB livres", d.Volume, float64(d.Free)/1e9)

	// A pasta do mundo ainda não existe e é medida sem ser criada.
	future := filepath.Join(dir, "mundos de amigos ção", "novo")
	f, err := Measure(future, now)
	if err != nil || f.Volume != d.Volume {
		t.Fatalf("%+v %v", f, err)
	}
	if _, err = os.Stat(filepath.Dir(future)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("medição criou a pasta", err)
	}
	if relative, err := Measure(".", now); err != nil || !relative.Known() {
		t.Fatal(relative, err)
	}
}

func TestMeasureRefusals(t *testing.T) {
	file := filepath.Join(t.TempDir(), "arquivo")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"", file} {
		if d, err := Measure(path, time.Now); !errors.Is(err, storage.ErrMeasure) || d.Known() {
			t.Fatal(path, d, err)
		}
	}
	if clamp(math.MaxUint64) != math.MaxInt64 || clamp(5) != 5 {
		t.Fatal("limite incorreto")
	}
}
