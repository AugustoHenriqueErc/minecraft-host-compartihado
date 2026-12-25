// Package ipc conecta o cliente ao supervisor exclusivamente pelo transporte local.
package ipc

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"

	v1 "github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/grpc/supervisor/v1"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

var ErrUnsafe = errors.New("diretório ou credencial local do supervisor inválidos")

const credentialFile = "supervisor.token"

type Server struct {
	Events    *supervisor.StatusStream
	api       *service
	server    *grpc.Server
	dir       string
	done      chan struct{}
	serveErr  error
	closeOnce sync.Once
	closeErr  error
}

// Done sinaliza que o canal encerrou. Close recolhe o resultado e limpa a instância.
func (s *Server) Done() <-chan struct{} { return s.done }

// EnsurePrivateDir cria ou valida a pasta local da instalação antes de abrir o diário.
func EnsurePrivateDir(dir string) error {
	if !localPath(dir) {
		return ErrUnsafe
	}
	if err := makePrivateDir(dir); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	if !private(dir, true) {
		return ErrUnsafe
	}
	return nil
}

// Listen exige um caminho novo sob o diretório de execução privado do usuário.
// A recuperação de uma instância anterior cabe ao coordenador de inicialização.
func Listen(dir string, capacity int) (*Server, error) {
	return ListenWithController(dir, capacity, nil)
}

// ListenWithController habilita comandos somente quando há controle de partida injetado.
func ListenWithController(dir string, capacity int, controller *supervisor.Controller) (*Server, error) {
	if !localPath(dir) {
		return nil, ErrUnsafe
	}
	events, err := supervisor.NewStatusStream(capacity)
	if err != nil {
		return nil, err
	}
	if err = makePrivateDir(dir); err != nil {
		return nil, err
	}
	if !private(dir, true) {
		os.Remove(dir)
		return nil, ErrUnsafe
	}
	id := events.Status().Cursor.InstanceID
	listener, err := listenLocal(dir, id)
	if err != nil {
		os.Remove(dir)
		return nil, err
	}
	var secret [32]byte
	rand.Read(secret[:])
	path := filepath.Join(dir, credentialFile)
	f, err := os.CreateTemp(dir, ".token-*")
	if err == nil {
		_, err = f.Write(append([]byte(id), secret[:]...))
		err = errors.Join(err, f.Close())
		if err == nil && !private(f.Name(), false) {
			err = ErrUnsafe
		}
		if err == nil {
			err = os.Rename(f.Name(), path)
		}
		if err != nil {
			os.Remove(f.Name())
		}
	}
	if err != nil {
		listener.Close()
		os.Remove(dir)
		return nil, err
	}
	srv := authenticatedServer(secret[:])
	api := &service{events: events, controller: controller}
	v1.RegisterSupervisorServiceServer(srv, api)
	s := &Server{api: api, Events: events, server: srv, dir: dir, done: make(chan struct{})}
	go func() {
		defer close(s.done)
		if controller != nil {
			ctx, cancel := context.WithCancel(context.Background())
			finished := make(chan struct{})
			go func() {
				defer close(finished)
				if err := controller.RecoverPublications(ctx); err != nil && ctx.Err() == nil {
					_ = events.Publish(supervisor.Degraded)
				}
			}()
			defer func() { cancel(); <-finished }()
		}
		s.serveErr = srv.Serve(listener)
	}()
	return s, nil
}

func (s *Server) Close() error {
	s.closeOnce.Do(func() {
		s.server.Stop()
		<-s.done
		err := s.serveErr
		if errors.Is(err, grpc.ErrServerStopped) {
			err = nil
		}
		s.closeErr = errors.Join(err, os.Remove(filepath.Join(s.dir, credentialFile)), os.Remove(s.dir))
	})
	return s.closeErr
}

func authenticatedServer(secret []byte) *grpc.Server {
	expected := []byte("Bearer " + base64.RawURLEncoding.EncodeToString(secret))
	check := func(ctx context.Context) error {
		values := metadata.ValueFromIncomingContext(ctx, "authorization")
		if len(values) != 1 || subtle.ConstantTimeCompare([]byte(values[0]), expected) != 1 {
			return status.Error(codes.Unauthenticated, "credencial local recusada")
		}
		return nil
	}
	return grpc.NewServer(grpc.WaitForHandlers(true),
		grpc.UnaryInterceptor(func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
			if err := check(ctx); err != nil {
				return nil, err
			}
			return next(ctx, req)
		}),
		grpc.StreamInterceptor(func(srv any, stream grpc.ServerStream, _ *grpc.StreamServerInfo, next grpc.StreamHandler) error {
			if err := check(stream.Context()); err != nil {
				return err
			}
			return next(srv, stream)
		}))
}

func Dial(dir string) (*grpc.ClientConn, error) {
	if !localPath(dir) {
		return nil, ErrUnsafe
	}
	path := filepath.Join(dir, credentialFile)
	for _, name := range []string{dir, path} {
		if !private(name, name == dir) {
			if _, err := os.Lstat(name); errors.Is(err, os.ErrNotExist) {
				return nil, os.ErrNotExist
			}
			// A instância pode ter publicado a credencial entre as duas leituras.
			if !private(name, name == dir) {
				return nil, ErrUnsafe
			}
		}
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	const size = 36 + 32
	data, err := io.ReadAll(io.LimitReader(f, size+1))
	if err != nil || len(data) != size {
		return nil, ErrUnsafe
	}
	id := string(data[:36])
	if u, err := uuid.Parse(id); err != nil || u.String() != id {
		return nil, ErrUnsafe
	}
	return connect(dir, id, data[36:])
}

func connect(dir, id string, secret []byte) (*grpc.ClientConn, error) {
	// O dialer ignora o destino gRPC e nunca usa TCP ou proxy.
	options := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return dialLocal(ctx, dir, id) }),
		grpc.WithNoProxy(),
	}
	if secret != nil {
		options = append(options, grpc.WithPerRPCCredentials(credential{secret}))
	}
	return grpc.NewClient("passthrough:///minehost", options...)
}

type credential struct{ secret []byte }

func (c credential) String() string                 { return "[credencial local]" }
func (c credential) GoString() string               { return c.String() }
func (c credential) RequireTransportSecurity() bool { return false }
func (c credential) GetRequestMetadata(context.Context, ...string) (map[string]string, error) {
	return map[string]string{"authorization": "Bearer " + base64.RawURLEncoding.EncodeToString(c.secret)}, nil
}
