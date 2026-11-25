package web

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/confapi"
	"github.com/noahzmr/testudo/internal/engine"
	"github.com/noahzmr/testudo/internal/infra"
	"github.com/noahzmr/testudo/internal/nac"
	"github.com/noahzmr/testudo/internal/storage"
	"github.com/noahzmr/testudo/internal/tsdb"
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
	if err != nil {
		return nil, err
	}
	// How reading it goes (network devices ADR N3): unreachable, retried at.
	out := struct {
		*infra.Device
		Health *infra.Health `json:"health,omitempty"`
	}{Device: d}
	if h, ok := a.e.InfraHealth(id); ok {
		out.Health = &h
	}
	return out, nil
}

func (a infraAPI) ReadNow(id string) bool { return a.e.InfraReadNow(id) }

func (a infraAPI) Controllers() any { return a.e.Controllers() }

func (a infraAPI) Findings(ctx context.Context, device string) (any, error) {
	return a.e.InfraFindings(ctx, device)
}

func (a infraAPI) Locate(ctx context.Context, q string) (any, error) {
	l, err := a.e.InfraLocate(ctx, q)
	if errors.Is(err, engine.ErrNotLocated) {
		return nil, confapi.ErrNotLocated
	}
	return l, err
}

func (a infraAPI) DeviceData(ctx context.Context, id, what string, q url.Values) (any, error) {
	if _, err := a.e.InfraDevice(ctx, id); errors.Is(err, storage.ErrNoInfraDevice) {
		return nil, confapi.ErrNoInfraDevice
	} else if err != nil {
		return nil, err
	}
	unix := func(k string, def time.Time) (time.Time, error) {
		v := q.Get(k)
		if v == "" {
			return def, nil
		}
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return time.Time{}, fmt.Errorf("%w: %s is not a Unix time", confapi.ErrInfraBadQuery, k)
		}
		return time.Unix(n, 0).UTC(), nil
	}
	snaps := a.e.InfraSnapshots()
	switch what {
	case "snapshots":
		if snaps == nil {
			return []time.Time{}, nil
		}
		ts, err := snaps.Times(id)
		if ts == nil {
			ts = []time.Time{}
		}
		return ts, err
	case "config":
		if snaps == nil {
			return nil, confapi.ErrNoInfraDevice
		}
		if q.Get("at") == "" {
			s, err := snaps.Latest(id)
			if errors.Is(err, infra.ErrNoSnapshot) {
				return nil, fmt.Errorf("%w: no snapshot yet", confapi.ErrNoInfraDevice)
			}
			return s, err
		}
		at, err := unix("at", time.Time{})
		if err != nil {
			return nil, err
		}
		s, err := snaps.Load(id, at)
		if errors.Is(err, infra.ErrNoSnapshot) {
			return nil, fmt.Errorf("%w: no snapshot at that time", confapi.ErrNoInfraDevice)
		}
		return s, err
	case "diff":
		if snaps == nil {
			return []infra.DiffRow{}, nil
		}
		from, err := unix("from", time.Time{})
		if err != nil {
			return nil, err
		}
		to, err := unix("to", time.Time{})
		if err != nil {
			return nil, err
		}
		a1, err1 := snaps.Load(id, from)
		var b infra.ConfigSnapshot
		var err2 error
		if to.IsZero() {
			b, err2 = snaps.Latest(id)
		} else {
			b, err2 = snaps.Load(id, to)
		}
		if err1 != nil || err2 != nil {
			return nil, fmt.Errorf("%w: from and to must name snapshots", confapi.ErrInfraBadQuery)
		}
		rows := infra.DiffConfig(a1, b)
		if rows == nil {
			rows = []infra.DiffRow{}
		}
		return map[string]any{"from": a1.At, "to": b.At, "rows": rows}, nil
	case "macs":
		ms, err := a.e.InfraMACs(ctx, id, "")
		if ms == nil {
			ms = []storage.MACSeen{}
		}
		return ms, err
	case "traffic":
		db := a.e.InfraPorts()
		if db == nil {
			return []tsdb.Line{}, nil
		}
		now := time.Now()
		from, err := unix("from", now.Add(-24*time.Hour))
		if err != nil {
			return nil, err
		}
		to, err := unix("to", now)
		if err != nil {
			return nil, err
		}
		match := tsdb.Labels{"device": id}
		if p := q.Get("port"); p != "" {
			match["port"] = p
		}
		in, step, err := db.Query("port_in_bps", match, from, to, 0)
		if err != nil {
			return nil, err
		}
		out, _, err := db.Query("port_out_bps", match, from, to, step)
		// Lines as /api/v1/metrics answers them: points [ms, avg, max].
		return map[string]any{"step": step.String(), "in": metricLines(in, 0), "out": metricLines(out, 0)}, err
	}
	return nil, fmt.Errorf("%w: %s", confapi.ErrInfraBadQuery, what)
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

// nacAPI is network access for the API.
type nacAPI struct{ e *engine.Engine }

func (a nacAPI) Sessions() any { return a.e.NACSessions() }
func (a nacAPI) Engine() any   { return a.e.NACEngine() }
func (a nacAPI) Impact() any   { return a.e.NACImpactNow() }
func (a nacAPI) Issue(ctx context.Context, csr, cn, endpoint, actor string) (any, error) {
	res, err := a.e.NACIssueClient(ctx, csr, cn, endpoint, actor)
	if err != nil && res.Serial == "" {
		return nil, err
	}
	return res, nil
}
func (a nacAPI) EnrolmentCode(endpoint, cn, authority string, days int, actor string) (any, error) {
	code, exp, err := a.e.NACEnrolmentCode(endpoint, cn, authority, time.Duration(days)*24*time.Hour, actor)
	if err != nil {
		return nil, err
	}
	return map[string]any{"code": code, "expires": exp, "est": "/.well-known/est/simpleenroll", "scep": "/cgi-bin/pkiclient.exe"}, nil
}
func (a nacAPI) Revoke(ctx context.Context, serial, reason, actor string) error {
	return a.e.NACRevoke(ctx, serial, reason, actor)
}
func (a nacAPI) Change(ctx context.Context, mac, action, actor string) (any, error) {
	act := nac.CoAReauthenticate
	if action == "disconnect" {
		act = nac.CoADisconnect
	}
	res, err := a.e.NACChange(ctx, mac, act, actor, "asked in the console")
	if err != nil && strings.Contains(err.Error(), "has no session") {
		return nil, confapi.ErrNACNoSession
	}
	if err != nil && res.Sent == "" {
		return nil, err
	}
	return res, nil
}
