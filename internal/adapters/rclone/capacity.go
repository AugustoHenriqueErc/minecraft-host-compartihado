package rclone

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/storage"
)

// DriveSpace consulta a conta do mesmo remoto usado para enviar os objetos.
func (o *Objects) DriveSpace(ctx context.Context) (storage.DriveReading, error) {
	if err := o.checkRemote(ctx); err != nil {
		return storage.DriveReading{}, err
	}
	var out bytes.Buffer
	// O diário desconta envios confirmados durante a consulta.
	start := time.Now()
	if err := o.client.stream(ctx, nil, &out, "about", "--json", o.remote); err != nil {
		return storage.DriveReading{}, fmt.Errorf("%w: %w", storage.ErrUnknownCapacity, err)
	}
	var usage struct {
		Free *int64 `json:"free"`
	}
	if json.Unmarshal(out.Bytes(), &usage) != nil || usage.Free == nil || *usage.Free < 0 {
		return storage.DriveReading{}, storage.ErrUnknownCapacity
	}
	return storage.DriveReading{Known: true, Free: *usage.Free, ObservedAt: start}, nil
}
