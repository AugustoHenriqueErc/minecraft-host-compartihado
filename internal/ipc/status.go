package ipc

import (
	"context"
	"sync/atomic"

	v1 "github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/grpc/supervisor/v1"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/supervisor"
	"google.golang.org/grpc"
)

type service struct {
	v1.UnimplementedSupervisorServiceServer
	events     *supervisor.StatusStream
	controller *supervisor.Controller
	reader     atomic.Pointer[supervisor.WorldReader]
}

func statusMessage(u supervisor.Update) *v1.Status {
	return &v1.Status{
		Cursor: &v1.Cursor{SupervisorInstanceId: u.Cursor.InstanceID, Sequence: u.Cursor.Sequence},
		State:  v1.SupervisorState(v1.SupervisorState_value["SUPERVISOR_STATE_"+string(u.State)]),
	}
}

func (s *service) GetStatus(context.Context, *v1.GetStatusRequest) (*v1.GetStatusResponse, error) {
	return &v1.GetStatusResponse{Status: statusMessage(s.events.Status())}, nil
}

func (s *service) WatchStatus(req *v1.WatchStatusRequest, stream grpc.ServerStreamingServer[v1.WatchStatusResponse]) error {
	after := supervisor.Cursor{InstanceID: req.After.GetSupervisorInstanceId(), Sequence: req.After.GetSequence()}
	return s.events.Watch(stream.Context(), after, func(u supervisor.Update) error {
		msg := &v1.WatchStatusResponse{LatestSequence: u.Latest}
		if u.Snapshot {
			msg.Update = &v1.WatchStatusResponse_Snapshot{Snapshot: statusMessage(u)}
		} else {
			msg.Update = &v1.WatchStatusResponse_Event{Event: statusMessage(u)}
		}
		return stream.Send(msg)
	})
}
