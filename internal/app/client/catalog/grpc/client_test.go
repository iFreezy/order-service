package cgrpc

import (
	"errors"
	"fmt"
	"testing"

	"github.com/iFreezy/order-service/internal/app/entity"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestNormalizeError(t *testing.T) {
	for _, tc := range []struct {
		input error
		want  error
	}{
		{status.Error(codes.NotFound, "product missing"), entity.ErrNotFound},
		{status.Error(codes.InvalidArgument, "invalid GUID"), entity.ErrIncorrectParameters},
		{status.Error(codes.AlreadyExists, "duplicate"), entity.ErrAlreadyExists},
		{status.Error(codes.Unavailable, "transport details"), entity.ErrInternal},
		{errors.New("unexpected error"), entity.ErrInternal},
	} {
		if got := normalizeError(fmt.Errorf("catalog call: %w", tc.input)); !errors.Is(got, tc.want) {
			t.Errorf("normalizeError(%v) = %v, want %v", tc.input, got, tc.want)
		}
	}
}
