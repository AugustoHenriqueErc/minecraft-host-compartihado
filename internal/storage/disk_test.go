package storage

import (
	"errors"
	"testing"
	"time"
)

func TestDiskReading(t *testing.T) {
	d := DiskReading{Volume: "c", Free: 18_250_000_000, ObservedAt: time.Unix(1, 0)}
	peak := Stage{Name: "checkpoint", Additional: []int64{6_250_000_000, 6_250_000_000, 3_750_000_000}}
	if err := d.Check(peak); err != nil {
		t.Fatal(err)
	}
	d.Free--
	var short *ShortageError
	if err := d.Check(peak); !errors.As(err, &short) || short.Constraint != LocalDisk || short.Deficit() != 1 {
		t.Fatal(err)
	}
	d.Free = CreateLocalFloor
	if err := d.CheckCreation(); err != nil {
		t.Fatal(err)
	}
	d.Free--
	if err := d.CheckCreation(); !errors.Is(err, ErrInsufficientSpace) {
		t.Fatal(err)
	}
	d.Free = 99
	if got := d.Level(50, 50); got != Low {
		t.Fatal(got)
	}
	for _, unknown := range []DiskReading{{}, {Volume: "c", Free: 1 << 40}, {Free: 1 << 40, ObservedAt: time.Unix(1, 0)}} {
		if err := errors.Join(unknown.CheckCreation()); !errors.Is(err, ErrUnknownCapacity) {
			t.Fatal(err)
		}
		if err := unknown.Check(peak); !errors.Is(err, ErrUnknownCapacity) || unknown.Level(1, 1) != Unknown {
			t.Fatal(err)
		}
	}
}

func TestCheckHostingDisk(t *testing.T) {
	ref := ObjectReference{Size: 3 * gigabyte, UncompressedSize: 5 * gigabyte}
	world := DiskReading{Volume: "world", Free: 18_250_000_000, ObservedAt: time.Unix(1, 0)}
	zips := world
	if err := CheckHostingDisk(world, zips, ref); err != nil {
		t.Fatal(err)
	}
	zips.Free--
	if err := CheckHostingDisk(world, zips, ref); !errors.Is(err, ErrInsufficientSpace) {
		t.Fatal(err)
	}
	world.Free = 14_500_000_000
	zips.Volume, zips.Free = "temp", 5_750_000_000
	if err := CheckHostingDisk(world, zips, ref); err != nil {
		t.Fatal(err)
	}
	zips.Free--
	if err := CheckHostingDisk(world, zips, ref); !errors.Is(err, ErrInsufficientSpace) {
		t.Fatal(err)
	}
	if err := CheckHostingDisk(world, DiskReading{}, ref); !errors.Is(err, ErrUnknownCapacity) {
		t.Fatal(err)
	}
}
