package storage

import (
	"errors"
	"time"
)

// LocalDisk identifica o disco do host como recurso limitante.
const LocalDisk Constraint = "LOCAL_DISK"

// DiskReading é uma medição do volume onde uma pasta está ou será criada.
type DiskReading struct {
	// Volume é igual para pastas que dividem o mesmo espaço livre.
	Volume string
	// Free considera o limite da conta que executa o Minehost.
	Free       int64
	ObservedAt time.Time
}

// Known distingue uma medição real do valor zero.
func (d DiskReading) Known() bool {
	return d.Volume != "" && d.Free >= 0 && !d.ObservedAt.IsZero()
}

// Check exige espaço para o maior pico das etapas neste volume, com a folga da
// D09. Reunir as pastas do mesmo Volume antes de montar as etapas.
func (d DiskReading) Check(stages ...Stage) error {
	if !d.Known() {
		return ErrUnknownCapacity
	}
	need, _, err := LocalNeed(stages...)
	if err != nil {
		return err
	}
	return d.require(need)
}

// CheckCreation aplica o piso preliminar antes de reservar o grupo.
func (d DiskReading) CheckCreation() error {
	if !d.Known() {
		return ErrUnknownCapacity
	}
	return d.require(CreateLocalFloor)
}

func (d DiskReading) require(need int64) error {
	b := Balance{Available: d.Free, Constraint: LocalDisk}
	return b.Check(need, 0)
}

// Level classifica o volume. next é a próxima etapa que pode ser adiada e
// protected, o espaço do salvamento local e da captura final.
func (d DiskReading) Level(next, protected int64) Level {
	return Reading{Known: d.Known(), Available: d.Free, Next: next, Protected: protected}.Level()
}

// ErrMeasure indica que o sistema não informou o espaço do volume.
var ErrMeasure = errors.New("não foi possível medir o espaço do disco")

// CheckHostingDisk considera o pico da compactação com o mundo ativo, a
// captura isolada e um ZIP. A cópia anterior já ocupa o espaço medido.
func CheckHostingDisk(world, zips DiskReading, ref ObjectReference) error {
	if !world.Known() || !zips.Known() {
		return ErrUnknownCapacity
	}
	expanded, err := Estimate(ref.UncompressedSize)
	if err != nil {
		return err
	}
	compressed, err := Estimate(ref.Size)
	if err != nil {
		return err
	}
	peak := Stage{Name: "compactação", Additional: []int64{expanded, expanded}}
	if world.Volume == zips.Volume {
		world.Free = min(world.Free, zips.Free)
		peak.Additional = append(peak.Additional, compressed)
	} else if err = zips.Check(Stage{Name: "ZIP", Additional: []int64{compressed}}); err != nil {
		return err
	}
	return world.Check(peak)
}
