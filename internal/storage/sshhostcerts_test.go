package storage

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestSSHHostCerts(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	for i, c := range []SSHHostCert{
		{Serial: "01", ResourceID: "db", ResourceName: "db", Principals: []string{"db1.corp.example"}, HostKeyFP: "SHA256:a", IssuedAt: now, ValidUntil: now.AddDate(1, 0, 0), IssuedBy: "admin"},
		{Serial: "02", ResourceID: "db", ResourceName: "db", Principals: []string{"db1.corp.example", "100.70.0.1"}, HostKeyFP: "SHA256:a", IssuedAt: now, ValidUntil: now.AddDate(1, 1, 0), IssuedBy: "token"},
		{Serial: "03", ResourceID: "git", ResourceName: "git", HostKeyFP: "SHA256:b", IssuedAt: now, ValidUntil: now.AddDate(0, 6, 0), IssuedBy: "admin"},
	} {
		if err := st.RecordSSHHostCert(ctx, c); err != nil {
			t.Fatalf("%d: %v", i, err)
		}
	}
	got, err := st.NewestSSHHostCerts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got["db"].Serial != "02" || len(got["db"].Principals) != 2 || got["git"].Principals != nil ||
		!got["db"].ValidUntil.Equal(now.AddDate(1, 1, 0)) {
		t.Fatalf("%+v", got)
	}
}
