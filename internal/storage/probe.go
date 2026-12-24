package storage

// Folder identifica a pasta de um grupo na conta que executa a prova.
type Folder struct {
	ProjectID, GroupID, AccountID, FolderID string
}

// Probe mantém o conteúdo esperado independente do nome público do arquivo.
type Probe struct {
	ObjectID, Marker string
}

type ProbeJournal interface {
	BeginProbe(Folder) (Probe, bool, error)
	FinishProbe(Folder, Probe) error
}
