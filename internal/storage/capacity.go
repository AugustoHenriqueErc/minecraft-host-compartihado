package storage

import (
	"errors"
	"fmt"
	"math"
)

// Parâmetros iniciais da D09, em bytes e unidades decimais.
const (
	megabyte = 1_000_000
	gigabyte = 1000 * megabyte

	minGrowth  = 500 * megabyte
	localSlack = 2 * gigabyte

	// CreateLocalFloor e CreateDriveFloor são pisos preliminares.
	// Não garantem que a primeira publicação caberá.
	CreateLocalFloor = 5 * gigabyte
	CreateDriveFloor = 2 * gigabyte
)

// ErrInvalidSize indica medida negativa, ausente ou grande demais para calcular.
var ErrInvalidSize = errors.New("medida de armazenamento inválida")

// Estimate acrescenta a margem de crescimento a um tamanho medido.
// Não aplicar sobre outra estimativa, pois a margem seria contada duas vezes.
func Estimate(size int64) (int64, error) {
	if size <= 0 {
		return 0, ErrInvalidSize
	}
	growth := size / 4
	if size%4 != 0 {
		growth++
	}
	return sum(size, max(growth, minGrowth))
}

// HostingNeed soma um checkpoint e a revisão final, ambos estimados
// a partir do último arquivo compactado e verificado.
func HostingNeed(compressed int64) (int64, error) {
	e, err := Estimate(compressed)
	if err != nil {
		return 0, err
	}
	return sum(e, e)
}

// Stage descreve o espaço adicional simultâneo de uma etapa em um volume.
// Omitir arquivos já refletidos no espaço livre.
type Stage struct {
	Name       string
	Additional []int64
}

// LocalNeed devolve o maior pico entre as etapas com a folga da D09.
// Calcular separadamente para cada volume.
func LocalNeed(stages ...Stage) (bytes int64, peak string, err error) {
	if len(stages) == 0 {
		return 0, "", ErrInvalidSize
	}
	highest := int64(-1)
	for _, s := range stages {
		total, err := sum(s.Additional...)
		if err != nil {
			return 0, "", err
		}
		if total > highest {
			highest, peak = total, s.Name
		}
	}
	bytes, err = sum(highest, localSlack)
	return bytes, peak, err
}

// Constraint identifica qual saldo determina a capacidade.
type Constraint string

const (
	PersonalQuota Constraint = "PERSONAL_QUOTA"
	GroupQuota    Constraint = "GROUP_QUOTA"
	DriveSpace    Constraint = "DRIVE_SPACE"
)

// Quota combina limite, consumo próprio e reservas ainda fora do consumo.
type Quota struct{ Limit, Used, Reserved int64 }

// Account reúne as medidas da conta que fará o envio.
// Os valores são privados do titular e não devem ser expostos ao grupo.
type Account struct {
	Personal, Group Quota
	// DriveKnown é falso quando o saldo real não pôde ser confirmado.
	DriveKnown      bool
	DriveFree       int64
	PersonalReserve int64
	// PendingUploads contém somente envios ainda não refletidos em DriveFree.
	PendingUploads int64
}

// Balance contém os três saldos e o que limita o envio.
type Balance struct {
	Personal, Group, Drive int64
	Available              int64
	Constraint             Constraint
}

// Balance aplica as fórmulas da D20. Em empate, informa primeiro a cota pessoal.
func (a Account) Balance() (Balance, error) {
	if !a.DriveKnown {
		return Balance{}, ErrUnknownCapacity
	}
	for _, v := range []int64{
		a.Personal.Limit, a.Personal.Used, a.Personal.Reserved,
		a.Group.Limit, a.Group.Used, a.Group.Reserved,
		a.DriveFree, a.PersonalReserve, a.PendingUploads,
	} {
		if v < 0 {
			return Balance{}, ErrInvalidSize
		}
	}
	b := Balance{
		Personal: remaining(a.Personal.Limit, a.Personal.Used, a.Personal.Reserved),
		Group:    remaining(a.Group.Limit, a.Group.Used, a.Group.Reserved),
		Drive:    remaining(a.DriveFree, a.PersonalReserve, a.PendingUploads),
	}
	b.Available, b.Constraint = b.Personal, PersonalQuota
	if b.Group < b.Available {
		b.Available, b.Constraint = b.Group, GroupQuota
	}
	if b.Drive < b.Available {
		b.Available, b.Constraint = b.Drive, DriveSpace
	}
	return b, nil
}

// Check confere a próxima operação preservando o orçamento da revisão final.
// O resultado pode mudar e não concede a reserva do grupo.
func (b Balance) Check(next, final int64) error {
	required, err := sum(next, final)
	if err != nil {
		return err
	}
	c := Capacity{Known: true, Available: b.Available, Required: next, FinalReserve: final}
	if err := c.Eligible(); err != nil {
		return &ShortageError{Constraint: b.Constraint, Available: b.Available, Required: required, cause: err}
	}
	return nil
}

// ShortageError informa ao titular qual limite corrigir e quanto falta.
type ShortageError struct {
	Constraint          Constraint
	Available, Required int64
	cause               error
}

// Deficit devolve os bytes que faltam no saldo limitante.
func (e *ShortageError) Deficit() int64 { return e.Required - e.Available }

func (e *ShortageError) Error() string {
	return fmt.Sprintf("%v: faltam %d bytes em %s", e.cause, e.Deficit(), e.Constraint)
}

func (e *ShortageError) Unwrap() error { return e.cause }

// Level classifica um recurso para a próxima operação.
type Level string

const (
	Healthy  Level = "HEALTHY"
	Warning  Level = "WARNING"
	Low      Level = "LOW"
	Critical Level = "CRITICAL"
	Unknown  Level = "UNKNOWN"
)

// Reading descreve um único recurso. Avaliar disco e Drive separadamente.
type Reading struct {
	Known     bool
	Available int64
	// Next é o custo da próxima etapa que pode ser adiada, como um checkpoint.
	Next int64
	// Protected é o orçamento do salvamento local ou da publicação final.
	Protected int64
}

// Level devolve UNKNOWN para medidas inválidas. CRITICAL no Drive não
// autoriza encerrar a partida, pois a decisão depende do salvamento local.
func (r Reading) Level() Level {
	if !r.Known || r.Available < 0 {
		return Unknown
	}
	need, err := sum(r.Next, r.Protected)
	if err != nil {
		return Unknown
	}
	switch {
	case r.Available < r.Protected:
		return Critical
	case r.Available < need:
		return Low
	// Equivale a saldo > 120% da necessidade, sem arredondar nem estourar.
	case r.Available-need > need/5:
		return Healthy
	default:
		return Warning
	}
}

func remaining(total, used, reserved int64) int64 {
	if used >= total || reserved >= total-used {
		return 0
	}
	return total - used - reserved
}

func sum(values ...int64) (int64, error) {
	var total int64
	for _, v := range values {
		if v < 0 || total > math.MaxInt64-v {
			return 0, ErrInvalidSize
		}
		total += v
	}
	return total, nil
}
