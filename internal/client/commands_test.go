package client

import (
	"context"
	"errors"
	"testing"

	v1 "github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/grpc/supervisor/v1"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/session"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
)

type replyClient struct {
	v1.SupervisorServiceClient
	reply     *v1.Operation
	state     v1.SupervisorState
	requests  int
	requestID string
}

func (r *replyClient) GetStatus(context.Context, *v1.GetStatusRequest, ...grpc.CallOption) (*v1.GetStatusResponse, error) {
	return &v1.GetStatusResponse{Status: &v1.Status{Cursor: &v1.Cursor{SupervisorInstanceId: "instance"}, State: r.state}}, nil
}

func (r *replyClient) Start(_ context.Context, request *v1.StartRequest, _ ...grpc.CallOption) (*v1.StartResponse, error) {
	r.requests++
	r.requestID = request.RequestId
	return &v1.StartResponse{Operation: r.reply}, nil
}

func (r *replyClient) Stop(_ context.Context, request *v1.StopRequest, _ ...grpc.CallOption) (*v1.StopResponse, error) {
	r.requests++
	r.requestID = request.RequestId
	return &v1.StopResponse{Operation: r.reply}, nil
}

func TestSubmitPreservesRequestAfterInvalidReceipt(t *testing.T) {
	for _, kind := range []string{"start", "stop"} {
		for _, tc := range []struct {
			name  string
			reply *v1.Operation
		}{
			{"missing", nil},
			{"unknown-state", &v1.Operation{RequestId: "request", OperationId: "operation", Status: "FUTURE_STATE"}},
			{"wrong-request", &v1.Operation{RequestId: "other", OperationId: "operation", Status: "COMPLETED"}},
			{"missing-operation", &v1.Operation{RequestId: "request", Status: "COMPLETED"}},
		} {
			t.Run(kind+"/"+tc.name, func(t *testing.T) {
				remote := &replyClient{reply: tc.reply, state: v1.SupervisorState_SUPERVISOR_STATE_RUNNING}
				c := &Client{remote: remote}
				cmd := supervisor.Command{RequestID: "request", BaseRevisionID: "base"}
				if kind == "stop" {
					cmd.BaseRevisionID, cmd.SessionID = "", "session"
				}
				got, err := c.Submit(t.Context(), cmd)
				if !errors.Is(err, ErrInvalidStatus) || got != (Operation{RequestID: cmd.RequestID}) || remote.requests != 1 {
					t.Fatal("resposta inválida perdeu o pedido ou repetiu efeitos", got, err, remote.requests)
				}
			})
		}
	}
	remote := &replyClient{state: v1.SupervisorState_SUPERVISOR_STATE_RUNNING}
	c := &Client{remote: remote}
	got, err := c.Submit(t.Context(), supervisor.Command{BaseRevisionID: "base"})
	if !errors.Is(err, ErrInvalidStatus) || got.RequestID == "" || got.RequestID != remote.requestID || remote.requests != 1 {
		t.Fatal("identificador gerado não preservado", got, err)
	}
}

func TestUnknownSupervisorStateBlocksSubmit(t *testing.T) {
	remote := &replyClient{state: v1.SupervisorState(999)}
	got, err := (&Client{remote: remote}).Submit(t.Context(), supervisor.Command{RequestID: "request", BaseRevisionID: "base"})
	if !errors.Is(err, ErrInvalidStatus) || got.RequestID != "request" || remote.requests != 0 {
		t.Fatal("estado desconhecido permitiu comando", got, err)
	}
}

func TestReceiptAdditiveCompatibility(t *testing.T) {
	for _, state := range []session.Status{session.Pending, session.Executing, session.Waiting, session.Reconciling, session.Blocked, session.Cancelling, session.Cancelled, session.Completed, session.Failed} {
		t.Run(string(state), func(t *testing.T) {
			// Resposta anterior sem sessão/publicação e campo futuro desconhecido.
			data, err := proto.Marshal(&v1.Operation{RequestId: "request", OperationId: "operation", Status: string(state)})
			if err != nil {
				t.Fatal(err)
			}
			data = protowire.AppendTag(data, 100, protowire.BytesType)
			data = protowire.AppendString(data, "campo futuro")
			var decoded v1.Operation
			if err = proto.Unmarshal(data, &decoded); err != nil {
				t.Fatal(err)
			}
			got, err := receipt(&decoded, "request", "operation")
			if err != nil || got.Status != state || got.OperationID != "operation" || got.SessionID != "" || got.PublicationID != "" {
				t.Fatal(got, err)
			}
		})
	}
}
