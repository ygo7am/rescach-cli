package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// ErrMiss is returned when no live entry exists for a key.
var ErrMiss = errors.New("cache miss")

func entryPath(dir, key string) string {
	return filepath.Join(dir, key+".json")
}

func writeEntry(dir string, e Entry) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(dir, "entry-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(name)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return err
	}
	return os.Rename(name, entryPath(dir, e.Key))
}

func readEntry(dir, key string) (Entry, error) {
	var e Entry
	data, err := os.ReadFile(entryPath(dir, key))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return e, ErrMiss
		}
		return e, err
	}
	if err := json.Unmarshal(data, &e); err != nil {
		return e, err
	}
	return e, nil
}

func removeEntry(dir, key string) error {
	err := os.Remove(entryPath(dir, key))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
