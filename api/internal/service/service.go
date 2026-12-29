// Package service implements CommsgunService, one method per RPC. The kit's interceptor chain has
// authenticated, validated and authorized every call before a method runs.
package service

import (
	"context"
	"errors"
	"log/slog"

	"connectrpc.com/connect"
	kitstore "github.com/davcs86/homelab-tenant-kit/go/store"

	"github.com/davcs86/commsgun/api/internal/store"
	apiv1 "github.com/davcs86/commsgun/gen/commsgun/v1"
	apiv1connect "github.com/davcs86/commsgun/gen/commsgun/v1/commsgunv1connect"
)

// Service implements apiv1connect.CommsgunServiceHandler.
type Service struct {
	db  *kitstore.DB
	log *slog.Logger
	rt  *Runtime
}

var _ apiv1connect.CommsgunServiceHandler = (*Service)(nil)

// New returns the service over db; log receives the cause classes of internal errors.
func New(db *kitstore.DB, log *slog.Logger) *Service { return &Service{db: db, log: log} }

func (s *Service) GetStatus(context.Context, *connect.Request[apiv1.GetStatusRequest]) (*connect.Response[apiv1.GetStatusResponse], error) {
	return connect.NewResponse(&apiv1.GetStatusResponse{Ok: true}), nil
}

// internal logs the cause's class and returns an opaque error: the cause's text may name a table or quote stored text.
func (s *Service) internal(ctx context.Context, op string, cause error) error {
	s.log.ErrorContext(ctx, "service: "+op+" failed", slog.String("cause", store.CauseClass(cause)))
	return connect.NewError(connect.CodeInternal, errors.New("internal error"))
}
