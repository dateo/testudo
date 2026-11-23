package web

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/confapi"
	"github.com/noahzmr/testudo/internal/engine"
	"github.com/noahzmr/testudo/internal/storage"
)

// scanAPI gives the API the engine's scans, its errors in the API's terms.
type scanAPI struct{ e *engine.Engine }

func scanErr(err error) error {
	switch {
	case errors.Is(err, engine.ErrScanBusy):
		return confapi.ErrScanBusy
	case errors.Is(err, storage.ErrNoScan):
		return confapi.ErrNoScan
	case errors.Is(err, engine.ErrScanCompare):
		return fmt.Errorf("%w: %s", confapi.ErrScanCompare, strings.TrimPrefix(err.Error(), engine.ErrScanCompare.Error()+": "))
	}
	return err
}

func (a scanAPI) StartScan(ctx context.Context, actor, target, profile, ports string) (any, error) {
	sc, err := a.e.StartScan(ctx, actor, engine.ScanRequest{Target: target, Profile: profile, Ports: ports})
	return sc, scanErr(err)
}

func (a scanAPI) StopScan(ctx context.Context, id string) error {
	return scanErr(a.e.StopScan(ctx, id))
}

func (a scanAPI) ScanResult(ctx context.Context, id, against string) (any, error) {
	r, err := a.e.CompareScans(ctx, id, against)
	return r, scanErr(err)
}

func (a scanAPI) Scans(ctx context.Context, limit int) (any, error) {
	l, err := a.e.Scans(ctx, limit)
	if l == nil {
		l = []storage.Scan{}
	}
	return l, err
}

func (a scanAPI) ScansSeeing(ctx context.Context, ip string) (any, error) {
	l, err := a.e.ScansSeeing(ctx, ip)
	if l == nil {
		l = []engine.ScanSighting{}
	}
	return l, err
}

// infraAPI gives the API the engine's infrastructure discovery.
type infraAPI struct{ e *engine.Engine }

func (a infraAPI) Map(ctx context.Context) (any, error) { return a.e.InfraMap(ctx) }

func (a infraAPI) Device(ctx context.Context, id string) (any, error) {
	d, err := a.e.InfraDevice(ctx, id)
	if errors.Is(err, storage.ErrNoInfraDevice) {
		return nil, confapi.ErrNoInfraDevice
	}
	return d, err
}

func (a infraAPI) Changes(ctx context.Context, since time.Time, device string) (any, error) {
	return a.e.InfraChanges(ctx, since, device)
}

func (a infraAPI) Poll(ctx context.Context, actor string) (string, error) {
	job, err := a.e.StartInfraPoll(context.WithoutCancel(ctx), actor)
	switch {
	case errors.Is(err, engine.ErrInfraBusy):
		return "", confapi.ErrInfraBusy
	case errors.Is(err, engine.ErrInfraNone):
		return "", confapi.ErrInfraNone
	case errors.Is(err, engine.ErrInfraNotReady):
		return "", fmt.Errorf("%w: %s", confapi.ErrInfraNotReady, strings.TrimPrefix(err.Error(), engine.ErrInfraNotReady.Error()+": "))
	}
	return job, err
}

func (a infraAPI) Running() string { return a.e.InfraRunning() }
