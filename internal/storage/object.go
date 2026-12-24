// Package storage define a identidade física das capturas e os contratos de armazenamento.
package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"regexp"

	"github.com/google/uuid"
)

var (
	ErrMissing           = errors.New("objeto remoto inexistente")
	ErrObjectExists      = errors.New("objeto já existe e não pode ser sobrescrito")
	ErrIncomplete        = errors.New("envio incompleto")
	ErrChanged           = errors.New("objeto não corresponde ao digest esperado")
	ErrContentMismatch   = fmt.Errorf("%w: tamanho ou SHA-256 divergente", ErrChanged)
	ErrProtected         = errors.New("objeto ainda está protegido")
	ErrInsufficientSpace = errors.New("espaço insuficiente")
	ErrUnknownCapacity   = errors.New("capacidade desconhecida")
	ErrPermission        = errors.New("acesso insuficiente ao objeto")
	// ErrUnconfirmed exige consultar o objeto antes de repetir o efeito.
	ErrUnconfirmed = errors.New("resultado do armazenamento remoto não confirmado")
)

var digestPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

// ValidObjectID exige um UUID aleatório ou ordenado na forma canônica, para que
// um objeto nunca tenha dois nomes nem escape da pasta do mundo.
func ValidObjectID(id string) bool {
	u, err := uuid.Parse(id)
	return err == nil && u.String() == id && u.Variant() == uuid.RFC4122 && (u.Version() == 4 || u.Version() == 7)
}

// ObjectReference separa UUID lógico, ID físico e digest verificado.
type ObjectReference struct {
	ObjectID         string `json:"object_id"`
	FileID           string `json:"file_id,omitempty"`
	Path             string `json:"path"`
	Size             int64  `json:"bytes"`
	UncompressedSize int64  `json:"uncompressed_bytes"`
	SHA256           string `json:"sha256"`
}

// Valid confere a forma da referência. O ZIP pode superar o conteúdo original,
// pois regiões do Minecraft já são comprimidas e o formato acrescenta cabeçalhos.
func (r ObjectReference) Valid() bool {
	return r.ObjectID != "" && r.Path != "" && r.Size > 0 && r.UncompressedSize > 0 && digestPattern.MatchString(r.SHA256)
}

// Download permite conferir e extrair o mesmo arquivo sem reabrir o caminho.
type Download interface {
	io.ReadCloser
	io.ReaderAt
	Stat() (fs.FileInfo, error)
}

// ObjectStore exige que Complete só retorne depois de reler tamanho e hash.
// Upload recebe o objectID já registrado no diário, para que uma queda durante
// o envio não deixe um objeto sem vínculo. Nunca sobrescreve um objeto existente.
type ObjectStore interface {
	Upload(ctx context.Context, objectID string, src io.Reader, uncompressed int64) (ObjectReference, error)
	Complete(context.Context, ObjectReference) (ObjectReference, error)
	Read(context.Context, ObjectReference) (Download, error)
	Delete(context.Context, ObjectReference) error
}

// Capacity evita iniciar trabalho remoto com disponibilidade desconhecida.
type Capacity struct {
	Known                                       bool
	Available, Reserved, Required, FinalReserve int64
}

func (c Capacity) Eligible() error {
	if !c.Known {
		return ErrUnknownCapacity
	}
	if c.Available < 0 || c.Reserved < 0 || c.Required < 0 || c.FinalReserve < 0 {
		return ErrInsufficientSpace
	}
	if c.Available-c.Reserved < c.Required+c.FinalReserve {
		return ErrInsufficientSpace
	}
	return nil
}
