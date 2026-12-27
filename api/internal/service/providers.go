package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"

	"connectrpc.com/connect"
	"github.com/davcs86/homelab-tenant-kit/go/rpc"

	"github.com/davcs86/commsgun/api/internal/constants"
	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/provider"
	"github.com/davcs86/commsgun/api/internal/store"
	apiv1 "github.com/davcs86/commsgun/gen/commsgun/v1"
)

const (
	errUnknownType        = "unknown_type"
	errCredentialRequired = "credential_required"
	errDomainRequired     = "domain_required"
	errRegionRequired     = "region_required"
	errLimitRequired      = "limit_required"
	errLabelTaken         = "label_taken"
)

// pauseCredential is the overview's reason for a provider whose stored credential can no longer be read.
const pauseCredential = "credential"

func (rt *Runtime) provider(p store.Provider) *apiv1.Provider {
	return &apiv1.Provider{Channel: string(p.Channel), Id: p.ID, Type: p.Type, Label: p.Label, Domain: p.Domain, Region: p.Region,
		PerMinute: int64(p.Limits.PerMinute), PerDay: int64(p.Limits.PerDay), PerMonth: int64(p.Limits.PerMonth),
		Enabled: p.Enabled, Usable: rt.Pool.Usable(p), CreatedAt: ts(p.CreatedAt), UpdatedAt: ts(p.UpdatedAt)}
}

func (s *Service) ListProviders(ctx context.Context, _ *connect.Request[apiv1.ListProvidersRequest]) (*connect.Response[apiv1.ListProvidersResponse], error) {
	rt, err := s.runtime()
	if err != nil {
		return nil, err
	}
	providers, err := rt.Store.Providers(ctx)
	if err != nil {
		return nil, s.fail(ctx, "list providers", err)
	}
	out := &apiv1.ListProvidersResponse{DefaultPerMinute: constants.ProviderDefaultPerMinute}
	for _, p := range providers {
		out.Providers = append(out.Providers, rt.provider(p))
	}
	for _, t := range provider.Types() {
		if t.TestOnly && !rt.Config.AllowFake {
			continue
		}
		pt := &apiv1.ProviderType{Name: t.Name, Label: t.Label, NeedsCredential: t.Credential, NeedsDomain: t.Domain}
		for _, ch := range t.Channels {
			pt.Channels = append(pt.Channels, string(ch))
		}
		out.Types = append(out.Types, pt)
	}
	return connect.NewResponse(out), nil
}

// settings writes in's choices to p, whose type is t.
func settings(p *store.Provider, t provider.Type, in *apiv1.ProviderSettings) error {
	p.Label = in.GetLabel()
	p.Domain, p.Region = "", ""
	if t.Domain {
		p.Domain, p.Region = in.GetDomain(), in.GetRegion()
		if p.Domain == "" {
			return rpc.Refuse(connect.CodeInvalidArgument, errDomainRequired, rpc.WithField("settings.domain"))
		}
		if p.Region == "" {
			return rpc.Refuse(connect.CodeInvalidArgument, errRegionRequired, rpc.WithField("settings.region"))
		}
	}
	p.Limits = model.Limits{PerMinute: int(in.GetPerMinute()), PerDay: int(in.GetPerDay()), PerMonth: int(in.GetPerMonth())}
	if p.Limits.PerDay == 0 && p.Limits.PerMonth == 0 {
		return rpc.Refuse(connect.CodeInvalidArgument, errLimitRequired, rpc.WithField("settings.per_day"))
	}
	return nil
}

func (s *Service) providerFailure(ctx context.Context, op string, err error) error {
	if errors.Is(err, store.ErrLabelTaken) {
		return rpc.Refuse(connect.CodeAlreadyExists, errLabelTaken, rpc.WithField("settings.label"))
	}
	return s.fail(ctx, op, err)
}

func (s *Service) CreateProvider(ctx context.Context, req *connect.Request[apiv1.CreateProviderRequest]) (*connect.Response[apiv1.CreateProviderResponse], error) {
	rt, err := s.runtime()
	if err != nil {
		return nil, err
	}
	p := store.Provider{Channel: model.Channel(req.Msg.GetChannel()), Type: req.Msg.GetType(), Enabled: true}
	t, ok := provider.LookupType(p.Type, p.Channel)
	if !ok || t.TestOnly && !rt.Config.AllowFake {
		return nil, rpc.Refuse(connect.CodeInvalidArgument, errUnknownType, rpc.WithField("type"))
	}
	if err := settings(&p, t, req.Msg.GetSettings()); err != nil {
		return nil, err
	}
	suffix := make([]byte, constants.ProviderIDBytes)
	_, _ = rand.Read(suffix)
	p.ID = t.Name + "-" + hex.EncodeToString(suffix)
	if t.Credential {
		if req.Msg.GetCredential() == "" {
			return nil, rpc.Refuse(connect.CodeInvalidArgument, errCredentialRequired, rpc.WithField("credential"))
		}
		p.Credential = rt.Pool.Seal(p.Channel, p.ID, req.Msg.GetCredential())
	}
	if err := rt.Store.CreateProvider(ctx, rt.Clock.Now(), p); err != nil {
		return nil, s.providerFailure(ctx, "create provider", err)
	}
	s.log.InfoContext(ctx, "provider added", "provider", p.ID, "channel", string(p.Channel))
	saved, err := rt.Store.FindProvider(ctx, p.Channel, p.ID)
	if err != nil {
		return nil, s.fail(ctx, "find provider", err)
	}
	return connect.NewResponse(&apiv1.CreateProviderResponse{Provider: rt.provider(saved)}), nil
}

func (s *Service) UpdateProvider(ctx context.Context, req *connect.Request[apiv1.UpdateProviderRequest]) (*connect.Response[apiv1.UpdateProviderResponse], error) {
	rt, err := s.runtime()
	if err != nil {
		return nil, err
	}
	p, err := rt.Store.FindProvider(ctx, model.Channel(req.Msg.GetChannel()), req.Msg.GetId())
	if err != nil {
		return nil, s.fail(ctx, "find provider", err)
	}
	t, ok := provider.LookupType(p.Type, p.Channel)
	if !ok {
		return nil, rpc.Refuse(connect.CodeFailedPrecondition, errUnknownType)
	}
	if err := settings(&p, t, req.Msg.GetSettings()); err != nil {
		return nil, err
	}
	p.Enabled, p.Credential = req.Msg.GetEnabled(), nil
	if c := req.Msg.GetCredential(); t.Credential && c != "" {
		p.Credential = rt.Pool.Seal(p.Channel, p.ID, c)
	}
	if err := rt.Store.UpdateProvider(ctx, rt.Clock.Now(), p); err != nil {
		return nil, s.providerFailure(ctx, "update provider", err)
	}
	s.log.InfoContext(ctx, "provider changed", "provider", p.ID, "channel", string(p.Channel), "enabled", p.Enabled,
		"new_credential", p.Credential != nil)
	saved, err := rt.Store.FindProvider(ctx, p.Channel, p.ID)
	if err != nil {
		return nil, s.fail(ctx, "find provider", err)
	}
	return connect.NewResponse(&apiv1.UpdateProviderResponse{Provider: rt.provider(saved)}), nil
}

func (s *Service) DeleteProvider(ctx context.Context, req *connect.Request[apiv1.DeleteProviderRequest]) (*connect.Response[apiv1.DeleteProviderResponse], error) {
	rt, err := s.runtime()
	if err != nil {
		return nil, err
	}
	ch, id := model.Channel(req.Msg.GetChannel()), req.Msg.GetId()
	if err := rt.Store.DeleteProvider(ctx, rt.Clock.Now(), ch, id); err != nil {
		return nil, s.fail(ctx, "delete provider", err)
	}
	rt.Pool.Forget(ch, id)
	s.log.InfoContext(ctx, "provider deleted", "provider", id, "channel", string(ch))
	return connect.NewResponse(&apiv1.DeleteProviderResponse{}), nil
}
