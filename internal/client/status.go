// Package client fornece à CLI e à GUI o acesso ao supervisor local.
package client

import (
	"context"
	"errors"
	"strings"

	v1 "github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/grpc/supervisor/v1"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/ipc"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrUnauthorized  = errors.New("credencial local recusada. Confira a instância do supervisor")
	ErrUnavailable   = errors.New("comunicação com o supervisor interrompida")
	ErrInvalidStatus = errors.New("estado do supervisor inválido. Sincronize novamente")
)

type Client struct {
	conn   *grpc.ClientConn
	remote v1.SupervisorServiceClient
}

func Open(dir string) (*Client, error) {
	conn, err := ipc.Dial(dir)
	if err != nil {
		return nil, err
	}
	return &Client{conn: conn, remote: v1.NewSupervisorServiceClient(conn)}, nil
}

func (c *Client) Close() error { return c.conn.Close() }

func callError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if status.Code(err) == codes.Unauthenticated {
		return ErrUnauthorized
	}
	return ErrUnavailable
}

func decode(msg *v1.Status) (supervisor.Update, error) {
	cursor := msg.GetCursor()
	state, known := v1.SupervisorState_name[int32(msg.GetState())]
	if cursor.GetSupervisorInstanceId() == "" || !known || msg.GetState() == v1.SupervisorState_SUPERVISOR_STATE_UNSPECIFIED {
		return supervisor.Update{}, ErrInvalidStatus
	}
	return supervisor.Update{Cursor: supervisor.Cursor{InstanceID: cursor.SupervisorInstanceId, Sequence: cursor.Sequence}, State: supervisor.State(strings.TrimPrefix(state, "SUPERVISOR_STATE_")), Snapshot: true, Latest: cursor.Sequence}, nil
}

func (c *Client) Status(ctx context.Context) (supervisor.Update, error) {
	response, err := c.remote.GetStatus(ctx, &v1.GetStatusRequest{})
	if err != nil {
		return supervisor.Update{}, callError(ctx, err)
	}
	return decode(response.Status)
}

// Watch encerra só a assinatura quando o consumidor cancela ou devolve erro.
func (c *Client) Watch(ctx context.Context, after supervisor.Cursor, apply func(supervisor.Update) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	req := &v1.WatchStatusRequest{}
	if after.InstanceID != "" {
		req.After = &v1.Cursor{SupervisorInstanceId: after.InstanceID, Sequence: after.Sequence}
	}
	stream, err := c.remote.WatchStatus(ctx, req)
	if err != nil {
		return callError(ctx, err)
	}
	for {
		msg, err := stream.Recv()
		if err != nil {
			return callError(ctx, err)
		}
		snapshot := msg.GetSnapshot() != nil
		value := msg.GetSnapshot()
		if !snapshot {
			value = msg.GetEvent()
		}
		u, err := decode(value)
		if err != nil || msg.LatestSequence < u.Cursor.Sequence {
			return ErrInvalidStatus
		}
		if !snapshot && (after.InstanceID == "" || u.Cursor.InstanceID != after.InstanceID || u.Cursor.Sequence != after.Sequence+1) {
			return ErrInvalidStatus
		}
		u.Snapshot, u.Latest = snapshot, msg.LatestSequence
		if err = apply(u); err != nil {
			return err
		}
		after = u.Cursor
	}
}
