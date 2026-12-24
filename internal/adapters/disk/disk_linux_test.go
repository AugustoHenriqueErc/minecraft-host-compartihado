package disk

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
)

func TestBtrfsSubvolumesShareVolume(t *testing.T) {
	const fedora = `61 1 0:33 /root / rw,relatime shared:1 - btrfs /dev/nvme0n1p3 rw,subvol=/root
88 61 0:33 /home /home rw,relatime shared:50 - btrfs /dev/nvme0n1p3 rw,subvol=/home
90 61 259:2 / /boot rw,relatime shared:52 - ext4 /dev/nvme0n1p2 rw
`
	get := func(id uint64) string {
		t.Helper()
		v, err := device(strings.NewReader(fedora), id)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	if get(61) != get(88) || get(61) == get(90) {
		t.Fatal(get(61), get(88), get(90))
	}
	if _, err := device(strings.NewReader(fedora), 6); err == nil {
		t.Fatal("montagem ausente aceita")
	}
}

func TestLinks(t *testing.T) {
	dir := t.TempDir()
	broken, proc := filepath.Join(dir, "quebrado"), filepath.Join(dir, "proc")
	if err := errors.Join(os.Symlink(filepath.Join(dir, "ausente"), broken), os.Symlink("/proc", proc)); err != nil {
		t.Fatal(err)
	}
	if _, err := Measure(filepath.Join(broken, "mundo"), time.Now); !errors.Is(err, storage.ErrMeasure) {
		t.Fatal(err)
	}
	here, err := Measure(dir, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	other, err := Measure(proc, time.Now)
	if err != nil || other.Volume == here.Volume {
		t.Fatal("link não seguido", other, err)
	}
}
