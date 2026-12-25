package group

import (
	"strings"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
)

const linkPrefix = "minehost://group/"

func ParseLink(raw string) (session.Key, error) {
	path, ok := strings.CutPrefix(raw, linkPrefix)
	project, id, split := strings.Cut(path, "/")
	if !ok || !split || !ValidID(project) || !ValidID(id) {
		return session.Key{}, session.ErrInvalid
	}
	return session.Key{ProjectID: project, GroupID: id}, nil
}
