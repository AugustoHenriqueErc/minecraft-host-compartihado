package rclone

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"os"
	"path"
	"regexp"
	"strings"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
	"github.com/google/uuid"
)

var remoteName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]*$`)

// exitDirMissing vale tanto para pasta ainda não criada quanto para raiz inacessível.
const exitDirMissing = 3

type streamer interface {
	stream(ctx context.Context, stdin io.Reader, stdout io.Writer, args ...string) error
}

// Objects guarda as cópias de um mundo em uma pasta do remoto do grupo.
// Usa somente comandos sobre arquivos individuais, nunca sync (RNF03).
type Objects struct {
	drive             *DriveRemote
	client            streamer
	remote, dir, temp string
}

var _ storage.ObjectStore = (*Objects)(nil)

// DriveRemote reúne os identificadores esperados pelo operador. A senha
// e a autorização individual permanecem na configuração criptografada.
type DriveRemote struct {
	Name, FolderID, ClientID string
}

func (d DriveRemote) objects(c *Client, worldID, temp string, rest ...string) (*Objects, error) {
	if c == nil {
		return nil, storage.ErrChanged
	}
	if d.FolderID == "" || d.FolderID == "root" || d.FolderID == "appDataFolder" {
		return nil, ErrDriveFolder
	}
	if strings.TrimSpace(d.ClientID) == "" {
		return nil, ErrOAuthClient
	}
	o, err := newObjects(c, d.Name, temp, worldID, rest...)
	if err != nil {
		return nil, err
	}
	o.drive = &d
	return o, nil
}

// Snapshots acessa as revisões oficiais de um mundo. temp recebe os downloads
// e precisa ficar em um volume com espaço conferido pelo chamador.
func Snapshots(c *Client, remote DriveRemote, worldID, temp string) (*Objects, error) {
	return remote.objects(c, worldID, temp, "snapshots")
}

// Checkpoints acessa as capturas de recuperação de uma sessão.
func Checkpoints(c *Client, remote DriveRemote, worldID, sessionID, temp string) (*Objects, error) {
	if u, err := uuid.Parse(sessionID); err != nil || u.String() != sessionID {
		return nil, storage.ErrChanged
	}
	return remote.objects(c, worldID, temp, "checkpoints", sessionID)
}

func newObjects(c streamer, remote, temp, worldID string, rest ...string) (*Objects, error) {
	u, err := uuid.Parse(worldID)
	if err != nil || u.String() != worldID || !remoteName.MatchString(remote) || temp == "" {
		return nil, storage.ErrChanged
	}
	return &Objects{client: c, remote: remote + ":", dir: path.Join(append([]string{"worlds", worldID}, rest...)...), temp: temp}, nil
}

func (o *Objects) path(objectID string) (string, error) {
	if !storage.ValidObjectID(objectID) {
		return "", storage.ErrChanged
	}
	return path.Join(o.dir, objectID+".zip"), nil
}

type entry struct {
	Name, ID string
	Size     int64
	IsDir    bool
}

// find só devolve ErrMissing depois de confirmar a ausência.
// O Drive aceita nomes repetidos, então mais de um arquivo é divergência.
func (o *Objects) find(ctx context.Context, objectID string) (entry, error) {
	if err := o.checkRemote(ctx); err != nil {
		return entry{}, err
	}
	name := objectID + ".zip"
	var out bytes.Buffer
	err := o.client.stream(ctx, nil, &out, "lsjson", "--files-only", "--include", "/"+name, o.remote+o.dir)
	var failure *CommandError
	if errors.As(err, &failure) && failure.ExitCode == exitDirMissing {
		// Pasta não criada equivale a objeto ausente somente com a raiz acessível.
		if err = o.client.stream(ctx, nil, io.Discard, "lsjson", "--dirs-only", o.remote); err == nil {
			return entry{}, storage.ErrMissing
		}
	}
	if err != nil {
		return entry{}, unconfirmed(err)
	}
	var entries []entry
	if err = json.Unmarshal(out.Bytes(), &entries); err != nil {
		return entry{}, fmt.Errorf("%w: listagem ilegível", storage.ErrUnconfirmed)
	}
	switch {
	case len(entries) == 0:
		return entry{}, storage.ErrMissing
	case len(entries) > 1 || entries[0].Name != name || entries[0].IsDir:
		return entry{}, storage.ErrChanged
	}
	return entries[0], nil
}

// Upload envia sem gravar outra cópia no disco e relê o resultado.
// Um erro não comprova ausência, pois pode restar um objeto parcial.
func (o *Objects) Upload(ctx context.Context, objectID string, src io.Reader, uncompressed int64) (storage.ObjectReference, error) {
	var ref storage.ObjectReference
	p, err := o.path(objectID)
	if err != nil || src == nil || uncompressed <= 0 {
		return ref, storage.ErrChanged
	}
	if _, err = o.find(ctx, objectID); err == nil || errors.Is(err, storage.ErrChanged) {
		return ref, storage.ErrObjectExists
	} else if !errors.Is(err, storage.ErrMissing) {
		return ref, err
	}
	// Se a captura local falhar, cancelar para não concluir um envio truncado.
	sending, cancel := context.WithCancel(ctx)
	defer cancel()
	in := &source{r: src, hash: sha256.New(), cancel: cancel}
	err = o.client.stream(sending, in, io.Discard, "rcat", o.remote+p)
	if ctx.Err() != nil {
		return ref, ctx.Err()
	}
	if in.err != nil {
		return ref, fmt.Errorf("%w: %w", storage.ErrIncomplete, in.err)
	}
	if err != nil {
		return ref, unconfirmed(err)
	}
	ref = storage.ObjectReference{ObjectID: objectID, Path: p, Size: in.size, UncompressedSize: uncompressed,
		SHA256: fmt.Sprintf("%x", in.hash.Sum(nil))}
	return o.Complete(ctx, ref)
}

// Complete relê todos os bytes no destino antes de confirmar a referência.
func (o *Objects) Complete(ctx context.Context, ref storage.ObjectReference) (storage.ObjectReference, error) {
	return o.fetch(ctx, ref, io.Discard)
}

// Read baixa para um arquivo temporário e só o entrega depois de conferido.
// Fechar o leitor remove o arquivo.
func (o *Objects) Read(ctx context.Context, ref storage.ObjectReference) (storage.Download, error) {
	f, err := os.CreateTemp(o.temp, ".download-*.zip")
	if err != nil {
		return nil, err
	}
	d := &download{f}
	if _, err = o.fetch(ctx, ref, f); err == nil {
		_, err = f.Seek(0, io.SeekStart)
	}
	if err != nil {
		return nil, errors.Join(err, d.Close())
	}
	return d, nil
}

// Delete exige a mesma identidade e confirma a ausência ao final. No Drive,
// evita a lixeira, que continuaria ocupando a cota. A autorização, o
// consentimento e as proteções da D26 cabem ao chamador.
func (o *Objects) Delete(ctx context.Context, ref storage.ObjectReference) error {
	if _, err := o.match(ctx, ref); err != nil {
		return err
	}
	if err := o.client.stream(ctx, nil, io.Discard, "deletefile", "--drive-use-trash=false", o.remote+ref.Path); err != nil {
		return unconfirmed(err)
	}
	if _, err := o.find(ctx, ref.ObjectID); !errors.Is(err, storage.ErrMissing) {
		return errors.Join(storage.ErrUnconfirmed, err)
	}
	return nil
}

// match confere a identidade sem baixar o conteúdo.
func (o *Objects) match(ctx context.Context, ref storage.ObjectReference) (entry, error) {
	p, err := o.path(ref.ObjectID)
	if err != nil || ref.Path != p || !ref.Valid() {
		return entry{}, storage.ErrChanged
	}
	e, err := o.find(ctx, ref.ObjectID)
	if err != nil {
		return entry{}, err
	}
	if ref.FileID != "" && ref.FileID != e.ID {
		return entry{}, storage.ErrChanged
	}
	if e.Size != ref.Size {
		return entry{}, storage.ErrContentMismatch
	}
	return e, nil
}

func (o *Objects) fetch(ctx context.Context, ref storage.ObjectReference, w io.Writer) (storage.ObjectReference, error) {
	e, err := o.match(ctx, ref)
	if err != nil {
		return ref, err
	}
	out := &sink{w: w, hash: sha256.New(), left: ref.Size}
	err = o.client.stream(ctx, nil, out, "cat", o.remote+ref.Path)
	switch {
	case ctx.Err() != nil:
		return ref, ctx.Err()
	case out.err != nil:
		return ref, out.err
	case err != nil:
		return ref, unconfirmed(err)
	case out.left != 0 || fmt.Sprintf("%x", out.hash.Sum(nil)) != ref.SHA256:
		return ref, storage.ErrContentMismatch
	}
	ref.FileID = e.ID
	return ref, nil
}

// unconfirmed preserva problemas locais e marca como incerta a falha do comando.
func unconfirmed(err error) error {
	var failure *CommandError
	if errors.As(err, &failure) {
		return fmt.Errorf("%w: %w", storage.ErrUnconfirmed, err)
	}
	return err
}

type source struct {
	r      io.Reader
	hash   hash.Hash
	size   int64
	err    error
	cancel context.CancelFunc
}

func (s *source) Read(b []byte) (int, error) {
	n, err := s.r.Read(b)
	s.hash.Write(b[:n])
	s.size += int64(n)
	if err != nil && err != io.EOF {
		s.err = err
		s.cancel()
	}
	return n, err
}

// sink distingue excesso remoto de falha ao gravar no disco local.
type sink struct {
	w    io.Writer
	hash hash.Hash
	left int64
	err  error
}

func (s *sink) Write(b []byte) (int, error) {
	if int64(len(b)) > s.left {
		s.err = storage.ErrChanged
		return 0, s.err
	}
	n, err := s.w.Write(b)
	s.hash.Write(b[:n])
	s.left -= int64(n)
	if err != nil {
		s.err = err
	}
	return n, err
}

type download struct{ *os.File }

func (d *download) Close() error {
	return errors.Join(d.File.Close(), os.Remove(d.File.Name()))
}
