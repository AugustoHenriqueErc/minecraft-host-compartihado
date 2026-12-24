package disk

import "golang.org/x/sys/windows"

func measure(dir string) (string, uint64, error) {
	path, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return "", 0, err
	}
	// O primeiro valor respeita a cota da conta, diferente do total livre.
	var free uint64
	if err = windows.GetDiskFreeSpaceEx(path, &free, nil, nil); err != nil {
		return "", 0, err
	}
	// O GUID reconhece o mesmo volume montado em outra letra ou pasta.
	mount := make([]uint16, windows.MAX_LONG_PATH)
	if err = windows.GetVolumePathName(path, &mount[0], uint32(len(mount))); err != nil {
		return "", 0, err
	}
	var name [windows.MAX_PATH]uint16
	if err = windows.GetVolumeNameForVolumeMountPoint(&mount[0], &name[0], uint32(len(name))); err != nil {
		return "", 0, err
	}
	return windows.UTF16ToString(name[:]), free, nil
}
