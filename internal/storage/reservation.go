package storage

import (
	"errors"
	"time"
)

var (
	// ErrNoQuota exige que o titular defina a cota pessoal e a contribuição do grupo.
	ErrNoQuota = errors.New("cota da conta não configurada")
	// ErrReservation indica dados incompletos, divergentes ou de objeto já encerrado.
	ErrReservation = errors.New("reserva de bytes incompatível")
)

// ReservationStatus acompanha os bytes de um objeto na conta do titular.
type ReservationStatus string

const (
	// Reserved compromete os bytes antes do envio e durante resultados incertos.
	Reserved ReservationStatus = "RESERVED"
	// Stored indica objeto verificado no Drive e contado como consumo.
	Stored ReservationStatus = "STORED"
	// Released é terminal. Um novo envio exige outro ObjectID.
	Released ReservationStatus = "RELEASED"
)

// Reservation vincula os bytes de um objeto à conta, ao mundo e à operação.
type Reservation struct {
	// AccountID identifica a conta do Drive, que pode atender a vários projetos.
	AccountID                   string
	ProjectID, GroupID, WorldID string
	ObjectID, OperationID       string
	Bytes                       int64
}

// Valid confere os campos necessários para reconciliar o objeto depois.
func (r Reservation) Valid() bool {
	return r.AccountID != "" && r.ProjectID != "" && r.GroupID != "" && r.WorldID != "" &&
		r.ObjectID != "" && r.OperationID != "" && r.Bytes > 0
}

// DriveReading é uma leitura do espaço livre real da conta.
type DriveReading struct {
	Known bool
	Free  int64
	// ObservedAt é o instante anterior à consulta. Objetos confirmados a partir
	// dele continuam descontados, pois a leitura pode não incluí-los.
	ObservedAt time.Time
}
