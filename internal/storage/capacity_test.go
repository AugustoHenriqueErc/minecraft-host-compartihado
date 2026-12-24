package storage

import (
	"errors"
	"math"
	"testing"
)

func TestCA77Estimate(t *testing.T) {
	for _, tc := range []struct {
		name       string
		size, want int64
	}{
		{"piso", 1, 500_000_001},
		{"limite do piso", 2 * gigabyte, 2_500_000_000},
		{"arredonda para cima", 2*gigabyte + 1, 2_500_000_002},
		{"compactado do exemplo", 3 * gigabyte, 3_750_000_000},
		{"extraído do exemplo", 5 * gigabyte, 6_250_000_000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Estimate(tc.size)
			if err != nil || got != tc.want {
				t.Fatalf("obtido %d, esperado %d, erro %v", got, tc.want, err)
			}
		})
	}
	for _, size := range []int64{-1, 0, math.MaxInt64} {
		if _, err := Estimate(size); !errors.Is(err, ErrInvalidSize) {
			t.Errorf("Estimate(%d) = %v", size, err)
		}
	}
}

func TestCA77Example(t *testing.T) {
	drive, err := HostingNeed(3 * gigabyte)
	if err != nil || drive != 7_500_000_000 {
		t.Fatal(drive, err)
	}
	zip, err := Estimate(3 * gigabyte)
	if err != nil {
		t.Fatal(err)
	}
	world, err := Estimate(5 * gigabyte)
	if err != nil {
		t.Fatal(err)
	}
	// A cópia anterior já está no espaço livre e não entra em nenhuma etapa.
	local, peak, err := LocalNeed(
		Stage{Name: "download", Additional: []int64{zip, world}},
		Stage{Name: "checkpoint", Additional: []int64{world, world, zip}},
	)
	if err != nil || local != 18_250_000_000 || peak != "checkpoint" {
		t.Fatal(local, peak, err)
	}
	if _, _, err = LocalNeed(); !errors.Is(err, ErrInvalidSize) {
		t.Fatal(err)
	}
	if _, _, err = LocalNeed(Stage{Additional: []int64{math.MaxInt64}}); !errors.Is(err, ErrInvalidSize) {
		t.Fatal(err)
	}
}

// account reproduz o exemplo da D20 com 18, 6 e 40 GB disponíveis.
func account() Account {
	return Account{
		Personal:   Quota{Limit: 150 * gigabyte, Used: 130 * gigabyte, Reserved: 2 * gigabyte},
		Group:      Quota{Limit: 40 * gigabyte, Used: 33 * gigabyte, Reserved: gigabyte},
		DriveKnown: true, DriveFree: 62 * gigabyte, PersonalReserve: 20 * gigabyte, PendingUploads: 2 * gigabyte,
	}
}

func TestCA31SmallestBalance(t *testing.T) {
	for _, tc := range []struct {
		name       string
		change     func(*Account)
		want       int64
		constraint Constraint
	}{
		{"exemplo da D20", func(*Account) {}, 6 * gigabyte, GroupQuota},
		{"cota global", func(a *Account) { a.Personal.Limit = 135 * gigabyte }, 3 * gigabyte, PersonalQuota},
		{"reserva pessoal", func(a *Account) { a.PersonalReserve = 55 * gigabyte }, 5 * gigabyte, DriveSpace},
		{"uploads pendentes", func(a *Account) { a.PendingUploads = 40 * gigabyte }, 2 * gigabyte, DriveSpace},
		{"contribuição zero", func(a *Account) { a.Group.Limit = 0 }, 0, GroupQuota},
		{"consumo acima do limite", func(a *Account) { a.Personal.Limit = 1 }, 0, PersonalQuota},
		{"valores extremos", func(a *Account) { a.Group = Quota{0, math.MaxInt64, math.MaxInt64} }, 0, GroupQuota},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := account()
			tc.change(&a)
			b, err := a.Balance()
			if err != nil || b.Available != tc.want || b.Constraint != tc.constraint {
				t.Fatalf("%+v, erro %v", b, err)
			}
		})
	}
}

func TestCA31UnknownAndInvalid(t *testing.T) {
	a := account()
	a.DriveKnown = false
	if _, err := a.Balance(); !errors.Is(err, ErrUnknownCapacity) {
		t.Fatal(err)
	}
	a = account()
	a.Group.Used = -1
	if _, err := a.Balance(); !errors.Is(err, ErrInvalidSize) {
		t.Fatal(err)
	}
}

func TestCA31ExactAndOneByteShort(t *testing.T) {
	b, err := account().Balance()
	if err != nil {
		t.Fatal(err)
	}
	if err = b.Check(3*gigabyte, 3*gigabyte); err != nil {
		t.Fatal(err)
	}
	err = b.Check(3*gigabyte, 3*gigabyte+1)
	var short *ShortageError
	if !errors.As(err, &short) || !errors.Is(err, ErrInsufficientSpace) {
		t.Fatal(err)
	}
	if short.Deficit() != 1 || short.Constraint != GroupQuota {
		t.Fatalf("%+v", short)
	}
	if err = b.Check(-1, 0); !errors.Is(err, ErrInvalidSize) {
		t.Fatal(err)
	}
	if err = b.Check(math.MaxInt64, 1); !errors.Is(err, ErrInvalidSize) {
		t.Fatal(err)
	}
}

func TestCA79Levels(t *testing.T) {
	for _, tc := range []struct {
		name    string
		reading Reading
		want    Level
	}{
		{"acima de 120%", Reading{true, 121, 50, 50}, Healthy},
		{"120%", Reading{true, 120, 50, 50}, Warning},
		{"100%", Reading{true, 100, 50, 50}, Warning},
		{"falta um byte para o checkpoint", Reading{true, 99, 50, 50}, Low},
		{"só o orçamento final", Reading{true, 50, 50, 50}, Low},
		{"orçamento final em risco", Reading{true, 49, 50, 50}, Critical},
		{"publicação final sem espaço", Reading{true, 99, 0, 100}, Critical},
		{"necessidade não divisível, abaixo", Reading{true, 120, 1, 100}, Warning},
		{"necessidade não divisível, acima", Reading{true, 122, 1, 100}, Healthy},
		{"sem medição", Reading{false, 500, 50, 50}, Unknown},
		{"medida inválida", Reading{true, 500, -1, 50}, Unknown},
		{"soma excessiva", Reading{true, 500, math.MaxInt64, 1}, Unknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.reading.Level(); got != tc.want {
				t.Fatalf("obtido %s, esperado %s", got, tc.want)
			}
		})
	}
}
