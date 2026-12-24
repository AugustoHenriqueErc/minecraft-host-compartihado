//go:build rclone

package rclone

import (
	"context"
	"testing"
	"time"
)

// TestOfficialDownload baixa cerca de 32 MB da fonte oficial, sem conta Google.
func TestOfficialDownload(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	i, err := NewInstaller(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path, err := i.Ensure(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = probe(ctx, path); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if err = i.Verify(ctx); err != nil {
		t.Fatal(err)
	}
	t.Logf("%s instalado e reconferido em %v", Version, time.Since(start))
}
