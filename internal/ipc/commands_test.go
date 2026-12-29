package ipc

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	v1 "github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/adapters/grpc/supervisor/v1"
	"github.com/AugustoHenriqueErc/minecraft-host-compartihado/internal/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestAuthenticationFailures(t *testing.T) {
	for _, tc := range []struct {
		cause            error
		code             codes.Code
		reason, category string
		retry            bool
	}{
		{auth.ErrReauth, codes.Unauthenticated, "LOGIN_REQUIRED", "AUTHENTICATION", false},
		{auth.ErrSignedOut, codes.Unauthenticated, "LOGIN_REQUIRED", "AUTHENTICATION", false},
		{auth.ErrVault, codes.FailedPrecondition, "VAULT_UNAVAILABLE", "AUTHENTICATION", true},
		{auth.ErrRefresh, codes.Unavailable, "AUTH_UNAVAILABLE", "NETWORK", true},
		{errors.New("desconhecido"), codes.Internal, "INTERNAL_ERROR", "INTERNAL", false},
	} {
		t.Run(tc.reason+"/"+tc.cause.Error(), func(t *testing.T) {
			for index, translate := range []func(error) error{commandError, catalogError} {
				s := status.Convert(translate(fmt.Errorf("segredo-ficticio: %w", tc.cause)))
				if s.Code() != tc.code || len(s.Details()) != 1 || strings.Contains(s.String(), "segredo-ficticio") {
					t.Fatal(s)
				}
				f, ok := s.Details()[0].(*v1.Failure)
				// O catálogo preserva o código já publicado para falha transitória de consulta.
				reason := tc.reason
				if tc.cause == auth.ErrRefresh && index == 1 {
					reason = "WORLD_UNAVAILABLE"
				}
				if !ok || f.Code != reason || f.Category != tc.category || f.Retryable != tc.retry || f.Message == "" || f.Action == "" {
					t.Fatal(f)
				}
			}
		})
	}
}
