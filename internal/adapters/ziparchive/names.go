package ziparchive

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
)

const maxComponent = 255

// checkName aplica as restrições do Windows em todos os sistemas, para que uma
// cópia aceita no Fedora também possa ser extraída no outro PC.
func checkName(name string) error {
	if !utf8.ValidString(name) {
		return unsafe("nome sem UTF-8 válido", name)
	}
	for _, part := range strings.Split(name, "/") {
		switch {
		case part == "" || part == "." || part == "..":
			return unsafe("caminho absoluto, vazio ou fora do destino", name)
		case len(part) > maxComponent:
			return unsafe("nome longo demais", name)
		case strings.ContainsAny(part, `\<>:"|?*`) || strings.ContainsFunc(part, unicode.IsControl):
			return unsafe("caractere incompatível", name)
		case strings.HasSuffix(part, ".") || strings.HasSuffix(part, " "):
			return unsafe("final de nome incompatível", name)
		case reserved(part):
			return unsafe("nome reservado no Windows", name)
		}
	}
	return nil
}

// reserved considera a extensão, pois o Windows também trata NUL.txt como dispositivo.
func reserved(part string) bool {
	base, _, _ := strings.Cut(part, ".")
	base = strings.ToUpper(strings.TrimRight(base, " "))
	switch base {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	for _, device := range []string{"COM", "LPT"} {
		if n, ok := strings.CutPrefix(base, device); ok {
			return utf8.RuneCountInString(n) == 1 && strings.Contains("123456789¹²³", n)
		}
	}
	return false
}

type node struct {
	name string
	dir  bool
}

// tree detecta colisões entre nomes que diferem só por maiúsculas, inclusive
// nas pastas intermediárias, e arquivos usados também como pasta.
type tree map[string]node

func (t tree) add(name string, dir bool) error {
	for i, c := range name {
		if c == '/' {
			if err := t.put(name[:i], true, true); err != nil {
				return err
			}
		}
	}
	return t.put(name, dir, dir)
}

func (t tree) put(name string, dir, repeat bool) error {
	key := strings.ToLower(strings.ToUpper(name))
	old, found := t[key]
	if found && (!repeat || !old.dir || old.name != name) {
		return unsafe("colisão de nomes", name)
	}
	t[key] = node{name, dir}
	return nil
}

func unsafe(reason, name string) error {
	return fmt.Errorf("%w: %s em %q", storage.ErrUnsafeArchive, reason, name)
}
