// Package rclone prepara e usa uma cópia privada e verificada do rclone.
package rclone

import (
	"fmt"
	"runtime"
)

// Version é a única versão aceita por esta compilação do Minehost.
const Version = "v1.76.1"

// Package fixa a origem e o conteúdo de um pacote oficial.
type Package struct {
	// Name identifica versão e plataforma, sem extensão.
	Name string
	// ArchiveSHA256 vem do SHA256SUMS assinado pelo projeto.
	ArchiveSHA256 string
	ArchiveSize   int64
	// BinarySHA256 foi calculado do executável dentro do pacote conferido.
	BinarySHA256 string
	BinarySize   int64
	// Binary é o nome do executável na plataforma.
	Binary string
	// URLs contém fontes oficiais em ordem de preferência.
	URLs []string
}

// Fixar os hashes no código dispensa confiar no servidor durante o download.
// Para atualizar, conferir a assinatura do SHA256SUMS com a chave
// FBF737ECE9F8AB18604BD2AC93935E02FF3B54FA e substituir versão e valores juntos.
var packages = map[string]Package{
	"linux/amd64": {
		ArchiveSHA256: "76e009a1d5d9325eeec3f9e0f6140c48f7b06a8cc66cec4d8ce8f1024ffa6c31", ArchiveSize: 31742532,
		BinarySHA256: "61cf690cecc327eb3d9cfa0fcb2555f1a068c580ab59ae2bbd87f15ddd9c2192", BinarySize: 84680864,
	},
	"linux/arm64": {
		ArchiveSHA256: "3eef4b7ed3f71f9d8c37ab63939caafb35f61441819bb91c53b4ce5c1181c698", ArchiveSize: 28776577,
		BinarySHA256: "80f1eda994a7488173c699743d6cfdb03b163ebd7ca39bb782cf0bd2bec889c0", BinarySize: 77332640,
	},
	"windows/amd64": {
		ArchiveSHA256: "dd427474e0cdb8bf1461c742340c893f153ec7bede92e5c1c80659248ec1dfa8", ArchiveSize: 31728496,
		BinarySHA256: "a85e45ea173c71fba29698c784a2af6173a3baafc522e67b409c3de6c4ad80c7", BinarySize: 84426752,
	},
	"windows/arm64": {
		ArchiveSHA256: "66b5f01604aa913284689a6b0c1111523c4d8317d47650232cf995a9fe50f805", ArchiveSize: 28584004,
		BinarySHA256: "1de2dd43c0345bcb279917af88ff54bc3a00fe178433d0f490f0348f8cb89028", BinarySize: 77034496,
	},
}

// Official devolve o pacote para o sistema e a arquitetura em execução.
func Official() (Package, error) { return official(runtime.GOOS, runtime.GOARCH) }

func official(goos, goarch string) (Package, error) {
	p, ok := packages[goos+"/"+goarch]
	if !ok {
		return Package{}, fmt.Errorf("%w: %s/%s", ErrUnsupported, goos, goarch)
	}
	p.Name = "rclone-" + Version + "-" + goos + "-" + goarch
	p.Binary = "rclone"
	if goos == "windows" {
		p.Binary += ".exe"
	}
	file := Version + "/" + p.Name + ".zip"
	p.URLs = []string{
		"https://github.com/rclone/rclone/releases/download/" + file,
		"https://downloads.rclone.org/" + file,
	}
	return p, nil
}
