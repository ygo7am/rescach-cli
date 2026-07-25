package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		if errors.Is(err, ErrMiss) {
			fmt.Fprintln(os.Stderr, "miss")
			os.Exit(3)
		}
		fmt.Fprintln(os.Stderr, "rescach:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("rescach", flag.ContinueOnError)
	dir := fs.String("dir", "cache", "directory holding cache entries")
	ttl := fs.Duration("ttl", 10*time.Minute, "entry lifetime")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *ttl <= 0 {
		return errors.New("ttl must be positive")
	}
	rest := fs.Args()
	if len(rest) == 0 {
		return errors.New("expected command: put, get, prune, stats")
	}
	c := New(*dir, *ttl)
	switch rest[0] {
	case "put":
		return cmdPut(c, rest[1:])
	case "get":
		return cmdGet(c, rest[1:])
	case "prune":
		return cmdPrune(c)
	case "stats":
		return cmdStats(c)
	default:
		return fmt.Errorf("unknown command %q", rest[0])
	}
}

func cmdPut(c *Cache, args []string) error {
	fs := flag.NewFlagSet("put", flag.ContinueOnError)
	method := fs.String("method", "GET", "request method")
	url := fs.String("url", "", "request URL or path")
	body := fs.String("body", "", "request body, valid JSON when set")
	status := fs.Int("status", 200, "response status to store")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *url == "" {
		return errors.New("put needs -url")
	}
	if *body != "" && !json.Valid([]byte(*body)) {
		return errors.New("body is not valid JSON")
	}
	entry, err := c.Put(*method, *url, *status, *body)
	if err != nil {
		return err
	}
	fmt.Printf("%s %s\n", entry.Key, entry.ExpiresAt.UTC().Format(time.RFC3339))
	return nil
}

func cmdGet(c *Cache, args []string) error {
	fs := flag.NewFlagSet("get", flag.ContinueOnError)
	method := fs.String("method", "GET", "request method")
	url := fs.String("url", "", "request URL or path")
	body := fs.String("body", "", "request body")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *url == "" {
		return errors.New("get needs -url")
	}
	entry, err := c.Lookup(*method, *url, *body)
	if err != nil {
		return err
	}
	fmt.Println(entry.Body)
	return nil
}

func cmdPrune(c *Cache) error {
	rep, err := c.Prune()
	if err != nil {
		return err
	}
	fmt.Printf("scanned=%d removed=%d kept=%d\n", rep.Scanned, rep.Removed, rep.Kept)
	return nil
}

func cmdStats(c *Cache) error {
	st, err := c.Stats()
	if err != nil {
		return err
	}
	fmt.Printf("entries=%d expired=%d bytes=%d\n", st.Entries, st.Expired, st.Bytes)
	return nil
}
