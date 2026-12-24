package disk

import (
	"bufio"
	"errors"
	"io"
	"math/bits"
	"os"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

func measure(dir string) (string, uint64, error) {
	var s unix.Statfs_t
	if err := unix.Statfs(dir, &s); err != nil {
		return "", 0, err
	}
	// Bavail exclui os blocos reservados ao administrador.
	high, free := bits.Mul64(s.Bavail, uint64(s.Bsize))
	if high != 0 {
		return "", 0, errors.New("espaço informado fora do limite")
	}
	var x unix.Statx_t
	if err := unix.Statx(unix.AT_FDCWD, dir, 0, unix.STATX_MNT_ID, &x); err != nil {
		return "", 0, err
	}
	if x.Mask&unix.STATX_MNT_ID == 0 {
		return "", 0, errors.New("identidade da montagem indisponível")
	}
	f, err := os.Open("/proc/self/mountinfo")
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	volume, err := device(f, x.Mnt_id)
	return volume, free, err
}

// device devolve o dispositivo do sistema de arquivos montado. No btrfs do
// Fedora, / e /home são subvolumes com st_dev e fsid diferentes, mas dividem o
// mesmo espaço e aparecem aqui com o mesmo dispositivo.
func device(mountinfo io.Reader, id uint64) (string, error) {
	lines := bufio.NewScanner(mountinfo)
	for lines.Scan() {
		fields := strings.Fields(lines.Text())
		if len(fields) > 2 && fields[0] == strconv.FormatUint(id, 10) {
			return fields[2], nil
		}
	}
	return "", errors.Join(errors.New("montagem não encontrada"), lines.Err())
}
