package web

import (
	"context"
	"errors"
	"fmt"
	"strings"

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
