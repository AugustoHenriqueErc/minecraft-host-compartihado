package session

// Capture descreve o ZIP final após salvar e fechar o mundo. A composição local
// fornece a conta do Drive e o perfil; esses valores não vêm da interface remota.
type Capture struct {
	Size, UncompressedSize            int64
	Digest, ProfileHash, DriveAccount string
}

func (c Capture) Valid() bool {
	return c.Size > 0 && c.Size < 1<<53 && c.UncompressedSize > 0 && c.UncompressedSize < 1<<53 &&
		hashPattern.MatchString(c.Digest) && hashPattern.MatchString(c.ProfileHash) && c.DriveAccount != ""
}
