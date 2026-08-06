package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func fixedCache(t *testing.T) (*Cache, time.Time) {
	t.Helper()
	now := time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)
	c := New(t.TempDir(), 10*time.Minute)
	c.Now = func() time.Time { return now }
	return c, now
}

func TestPutGetRoundTrip(t *testing.T) {
	c, _ := fixedCache(t)
	entry, err := c.Put("get", "/api/logs?page=1", 200, `{"items":[]}`)
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	got, err := c.Lookup("GET", "/api/logs?page=1", `{"items":[]}`)
	if err != nil {
		t.Fatalf("lookup: %v", err)
	}
	if got.Key != entry.Key || got.Body != entry.Body {
		t.Fatalf("round trip mismatch: %+v vs %+v", got, entry)
	}
}

func TestKeySeparatesRequests(t *testing.T) {
	base := RequestKey("GET", "/api/logs", "")
	if RequestKey("GET", "/api/logs", "x") == base {
		t.Fatal("body must change the key")
	}
	if RequestKey("get", "/api/logs", "") != base {
		t.Fatal("method case must not change the key")
	}
}

func TestGetDropsExpiredEntry(t *testing.T) {
	c, now := fixedCache(t)
	entry, err := c.Put("GET", "/api/logs", 200, `{}`)
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	c.Now = func() time.Time { return now.Add(11 * time.Minute) }
	if _, err := c.Get(entry.Key); !errors.Is(err, ErrMiss) {
		t.Fatalf("want ErrMiss, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(c.Dir, entry.Key+".json")); !os.IsNotExist(err) {
		t.Fatalf("expired file still present: %v", err)
	}
}

func TestPruneAndStats(t *testing.T) {
	c, now := fixedCache(t)
	for _, url := range []string{"/api/logs?a", "/api/logs?b"} {
		if _, err := c.Put("GET", url, 200, `{}`); err != nil {
			t.Fatalf("put %s: %v", url, err)
		}
	}
	c.Now = func() time.Time { return now.Add(11 * time.Minute) }
	if _, err := c.Put("GET", "/api/logs?c", 200, `{}`); err != nil {
		t.Fatalf("put fresh: %v", err)
	}

	rep, err := c.Prune()
	if err != nil {
		t.Fatalf("prune: %v", err)
	}
	if rep.Scanned != 3 || rep.Removed != 2 || rep.Kept != 1 {
		t.Fatalf("unexpected report: %+v", rep)
	}

	st, err := c.Stats()
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if st.Entries != 1 || st.Expired != 0 || st.Bytes == 0 {
		t.Fatalf("unexpected stats: %+v", st)
	}
}
