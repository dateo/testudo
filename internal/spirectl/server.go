package spirectl

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/spiffe/go-spiffe/v2/spiffeid"
	entryv1 "github.com/spiffe/spire-api-sdk/proto/spire/api/server/entry/v1"
	"github.com/spiffe/spire-api-sdk/proto/spire/api/types"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
)

// Server is the slice of the SPIRE Server API the controller uses.
type Server interface {
	ListEntries(ctx context.Context) ([]Entry, error)
	CreateEntries(ctx context.Context, es []Entry) error
	UpdateEntries(ctx context.Context, es []Entry) error
	DeleteEntries(ctx context.Context, ids []string) error
}

// batch bounds one batch call.
const batch = 100

// Client talks to a SPIRE server over its local API socket. Every caller
// there is an admin (SPIRE's allow_local), which is why the socket's
// directory is closed to everyone but root and the server.
type Client struct {
	conn  *grpc.ClientConn
	entry entryv1.EntryClient
}

// Dial connects to the server's local socket. It does not wait for the
// server: the first call fails while it is not there.
func Dial(socket string) (*Client, error) {
	conn, err := grpc.NewClient("unix://"+socket, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &Client{conn: conn, entry: entryv1.NewEntryClient(conn)}, nil
}

// Close ends the connection.
func (c *Client) Close() error { return c.conn.Close() }

// ListEntries returns every entry the server holds, page by page.
func (c *Client) ListEntries(ctx context.Context) ([]Entry, error) {
	var out []Entry
	token := ""
	for {
		resp, err := c.entry.ListEntries(ctx, &entryv1.ListEntriesRequest{PageSize: 500, PageToken: token})
		if err != nil {
			return nil, err
		}
		for _, e := range resp.GetEntries() {
			x, err := fromAPI(e)
			if err != nil {
				return nil, err
			}
			out = append(out, x)
		}
		if token = resp.GetNextPageToken(); token == "" {
			return out, nil
		}
	}
}

// CreateEntries creates entries with the IDs Testudo set.
func (c *Client) CreateEntries(ctx context.Context, es []Entry) error {
	var errs []error
	for i := 0; i < len(es); i += batch {
		var req entryv1.BatchCreateEntryRequest
		for _, e := range es[i:min(i+batch, len(es))] {
			req.Entries = append(req.Entries, toAPI(e))
		}
		resp, err := c.entry.BatchCreateEntry(ctx, &req)
		if err != nil {
			return err
		}
		for j, r := range resp.GetResults() {
			errs = append(errs, statusErr("create", es[i+j].ID, r.GetStatus()))
		}
	}
	return errors.Join(errs...)
}

// mask is every field Testudo sets.
var mask = &types.EntryMask{SpiffeId: true, ParentId: true, Selectors: true, X509SvidTtl: true,
	JwtSvidTtl: true, DnsNames: true, Hint: true}

// UpdateEntries makes entries what the model says, in the fields Testudo
// sets.
func (c *Client) UpdateEntries(ctx context.Context, es []Entry) error {
	var errs []error
	for i := 0; i < len(es); i += batch {
		req := entryv1.BatchUpdateEntryRequest{InputMask: mask}
		for _, e := range es[i:min(i+batch, len(es))] {
			req.Entries = append(req.Entries, toAPI(e))
		}
		resp, err := c.entry.BatchUpdateEntry(ctx, &req)
		if err != nil {
			return err
		}
		for j, r := range resp.GetResults() {
			errs = append(errs, statusErr("update", es[i+j].ID, r.GetStatus()))
		}
	}
	return errors.Join(errs...)
}

// DeleteEntries deletes entries by ID.
func (c *Client) DeleteEntries(ctx context.Context, ids []string) error {
	var errs []error
	for i := 0; i < len(ids); i += batch {
		resp, err := c.entry.BatchDeleteEntry(ctx, &entryv1.BatchDeleteEntryRequest{Ids: ids[i:min(i+batch, len(ids))]})
		if err != nil {
			return err
		}
		for _, r := range resp.GetResults() {
			errs = append(errs, statusErr("delete", r.GetId(), r.GetStatus()))
		}
	}
	return errors.Join(errs...)
}

func statusErr(op, id string, s *types.Status) error {
	if s == nil || codes.Code(s.GetCode()) == codes.OK {
		return nil
	}
	return fmt.Errorf("spire: %s entry %s: %s (%s)", op, id, s.GetMessage(), codes.Code(s.GetCode()))
}

func toAPI(e Entry) *types.Entry {
	out := &types.Entry{
		Id:          e.ID,
		SpiffeId:    &types.SPIFFEID{TrustDomain: e.SPIFFEID.TrustDomain().Name(), Path: e.SPIFFEID.Path()},
		ParentId:    &types.SPIFFEID{TrustDomain: e.ParentID.TrustDomain().Name(), Path: e.ParentID.Path()},
		X509SvidTtl: int32(e.X509TTL / time.Second),
		JwtSvidTtl:  int32(e.JWTTTL / time.Second),
		DnsNames:    e.DNSNames,
		Hint:        e.Hint,
	}
	for _, s := range e.Selectors {
		out.Selectors = append(out.Selectors, &types.Selector{Type: s.Type, Value: s.Value})
	}
	return out
}

func fromAPI(e *types.Entry) (Entry, error) {
	id, err := apiID(e.GetSpiffeId())
	if err != nil {
		return Entry{}, fmt.Errorf("spire: entry %s: %w", e.GetId(), err)
	}
	parent, err := apiID(e.GetParentId())
	if err != nil {
		return Entry{}, fmt.Errorf("spire: entry %s: %w", e.GetId(), err)
	}
	out := Entry{ID: e.GetId(), SPIFFEID: id, ParentID: parent,
		X509TTL: time.Duration(e.GetX509SvidTtl()) * time.Second, JWTTTL: time.Duration(e.GetJwtSvidTtl()) * time.Second,
		DNSNames: e.GetDnsNames(), Hint: e.GetHint()}
	for _, s := range e.GetSelectors() {
		out.Selectors = append(out.Selectors, Selector{s.GetType(), s.GetValue()})
	}
	return out, nil
}

func apiID(x *types.SPIFFEID) (spiffeid.ID, error) {
	td, err := spiffeid.TrustDomainFromString(x.GetTrustDomain())
	if err != nil {
		return spiffeid.ID{}, err
	}
	return spiffeid.FromPath(td, x.GetPath())
}

// Reconcile brings the server in step with want and returns what it
// changed. Failures of single entries do not stop the others; they come
// back joined.
func Reconcile(ctx context.Context, srv Server, want Desired) (Plan, error) {
	have, err := srv.ListEntries(ctx)
	if err != nil {
		return Plan{}, fmt.Errorf("spire: list entries: %w", err)
	}
	p := Diff(want, have)
	var errs []error
	if len(p.Delete) > 0 {
		errs = append(errs, srv.DeleteEntries(ctx, p.Delete))
	}
	if len(p.Update) > 0 {
		errs = append(errs, srv.UpdateEntries(ctx, p.Update))
	}
	if len(p.Create) > 0 {
		errs = append(errs, srv.CreateEntries(ctx, p.Create))
	}
	return p, errors.Join(errs...)
}
