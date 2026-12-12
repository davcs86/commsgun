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

// New returns the service over db; log receives the causes of internal errors.
func New(db *kitstore.DB, log *slog.Logger) *Service { return &Service{db: db, log: log} }

func (s *Service) GetStatus(context.Context, *connect.Request[apiv1.GetStatusRequest]) (*connect.Response[apiv1.GetStatusResponse], error) {
	return connect.NewResponse(&apiv1.GetStatusResponse{Ok: true}), nil
}

func (s *Service) CreateItem(ctx context.Context, req *connect.Request[apiv1.CreateItemRequest]) (*connect.Response[apiv1.CreateItemResponse], error) {
	it, err := store.CreateItem(ctx, s.db, req.Msg.GetTitle())
	if err != nil {
		return nil, s.internal(ctx, "create item", err)
	}
	return connect.NewResponse(&apiv1.CreateItemResponse{Item: &apiv1.Item{Id: it.ID, Title: it.Title}}), nil
}

func (s *Service) ListItems(ctx context.Context, _ *connect.Request[apiv1.ListItemsRequest]) (*connect.Response[apiv1.ListItemsResponse], error) {
	items, err := store.ListItems(ctx, s.db)
	if err != nil {
		return nil, s.internal(ctx, "list items", err)
	}
	res := &apiv1.ListItemsResponse{}
	for _, it := range items {
		res.Items = append(res.Items, &apiv1.Item{Id: it.ID, Title: it.Title})
	}
	return connect.NewResponse(res), nil
}

// internal logs the cause and returns an opaque error: the cause may name a table or a file.
// Never log request content here.
func (s *Service) internal(ctx context.Context, op string, cause error) error {
	s.log.ErrorContext(ctx, "service: "+op+" failed", slog.String("error", cause.Error()))
	return connect.NewError(connect.CodeInternal, errors.New("internal error"))
}
