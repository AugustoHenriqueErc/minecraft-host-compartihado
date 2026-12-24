package storage

import "errors"

var (
	// ErrUnsafeArchive indica nome, tipo ou tamanho recusado antes da extração.
	ErrUnsafeArchive = errors.New("arquivo compactado inseguro")
	// ErrInvalidArchive indica formato ilegível, corrompido ou sem conteúdo obrigatório.
	ErrInvalidArchive = errors.New("arquivo compactado inválido")
	// ErrTargetExists impede substituir uma cópia existente durante a extração.
	ErrTargetExists = errors.New("destino da extração já existe")
)

// ArchiveCheck reúne a referência confiável e os limites de uma extração.
type ArchiveCheck struct {
	// Size, UncompressedSize e SHA256 vêm da revisão publicada, nunca do arquivo.
	Size, UncompressedSize int64
	SHA256                 string
	// MaxBytes limita o conteúdo extraído conforme o espaço disponível.
	MaxBytes int64
	MaxFiles int
	// AllowedFiles contém caminhos exatos do perfil local, nunca do ZIP recebido.
	AllowedFiles map[string]bool
	// Required lista arquivos que precisam existir com conteúdo, como level.dat.
	Required []string
	// VerifyOnly confere uma extração anterior sem criar nem alterar arquivos.
	VerifyOnly bool
	// BeforeRename registra a intenção depois de validar a pasta temporária.
	BeforeRename func() error
}

// Valid recusa verificações incompletas, que deixariam a extração sem limite.
func (c ArchiveCheck) Valid() bool {
	return c.Size > 0 && c.UncompressedSize > 0 && digestPattern.MatchString(c.SHA256) &&
		c.MaxBytes > 0 && c.MaxFiles > 0 && len(c.Required) > 0 && len(c.AllowedFiles) > 0
}
