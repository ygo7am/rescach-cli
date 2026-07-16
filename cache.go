package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Entry is one cached JSON response plus the metadata needed to age it out.
type Entry struct {
	Key       string    `json:"key"`
	Method    string    `json:"method"`
	URL       string    `json:"url"`
	Status    int       `json:"status"`
	Body      string    `json:"body"`
	StoredAt  time.Time `json:"stored_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Expired reports whether the entry has reached its TTL.
func (e Entry) Expired(now time.Time) bool {
	return !now.Before(e.ExpiresAt)
}

// RequestKey builds the hex digest used as both filename and lookup key.
func RequestKey(method, url, body string) string {
	h := sha256.New()
	h.Write([]byte(strings.ToUpper(method)))
	h.Write([]byte{0})
	h.Write([]byte(url))
	h.Write([]byte{0})
	h.Write([]byte(body))
	return hex.EncodeToString(h.Sum(nil))
}

// Cache stores entries as individual JSON files under Dir.
type Cache struct {
	Dir string
	TTL time.Duration
	Now func() time.Time
}

// New returns a cache rooted at dir with the given entry lifetime.
func New(dir string, ttl time.Duration) *Cache {
	return &Cache{Dir: dir, TTL: ttl, Now: time.Now}
}

// Put writes an entry for the request triple and returns it.
func (c *Cache) Put(method, url string, status int, body string) (Entry, error) {
	now := c.Now()
	e := Entry{
		Key:       RequestKey(method, url, body),
		Method:    strings.ToUpper(method),
		URL:       url,
		Status:    status,
		Body:      body,
		StoredAt:  now,
		ExpiresAt: now.Add(c.TTL),
	}
	if err := writeEntry(c.Dir, e); err != nil {
		return Entry{}, err
	}
	return e, nil
}

// Get returns a live entry, deleting it once the TTL has passed.
func (c *Cache) Get(key string) (Entry, error) {
	e, err := readEntry(c.Dir, key)
	if err != nil {
		return Entry{}, err
	}
	if e.Expired(c.Now()) {
		_ = removeEntry(c.Dir, key)
		return Entry{}, ErrMiss
	}
	return e, nil
}

// Lookup hashes the request triple before calling Get.
func (c *Cache) Lookup(method, url, body string) (Entry, error) {
	return c.Get(RequestKey(method, url, body))
}

// PruneReport summarises one sweep of the cache directory.
type PruneReport struct {
	Scanned int
	Removed int
	Kept    int
}

// Prune deletes every expired or unreadable entry file.
func (c *Cache) Prune() (PruneReport, error) {
	var rep PruneReport
	items, err := os.ReadDir(c.Dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return rep, nil
		}
		return rep, err
	}
	now := c.Now()
	for _, item := range items {
		if item.IsDir() || filepath.Ext(item.Name()) != ".json" {
			continue
		}
		rep.Scanned++
		key := strings.TrimSuffix(item.Name(), ".json")
		e, err := readEntry(c.Dir, key)
		if err != nil || e.Expired(now) {
			_ = removeEntry(c.Dir, key)
			rep.Removed++
			continue
		}
		rep.Kept++
	}
	return rep, nil
}

// Stats is a point-in-time view of the cache directory.
type Stats struct {
	Entries int
	Expired int
	Bytes   int64
}

// Stats counts entries, expired entries and total bytes on disk.
func (c *Cache) Stats() (Stats, error) {
	var st Stats
	items, err := os.ReadDir(c.Dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return st, nil
		}
		return st, err
	}
	now := c.Now()
	for _, item := range items {
		if item.IsDir() || filepath.Ext(item.Name()) != ".json" {
			continue
		}
		info, err := item.Info()
		if err != nil {
			continue
		}
		st.Entries++
		st.Bytes += info.Size()
		key := strings.TrimSuffix(item.Name(), ".json")
		if e, err := readEntry(c.Dir, key); err == nil && e.Expired(now) {
			st.Expired++
		}
	}
	return st, nil
}
