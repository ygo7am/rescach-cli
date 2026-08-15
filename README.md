# rescach-cli

HTTP JSON responses get recomputed even when the same request shows up again
within a short window. This tool stores them on disk keyed by a hash of method,
URL and body, then drops anything older than the configured TTL.

## Behaviour

- key is sha256(method + url + body), stored as lowercase hex
- one file per entry at `cache/<key>.json`, replaced atomically via rename
- reads check expiry first and delete the file when it is stale
- `prune` sweeps the directory and reports scanned/removed/kept counts
- unreadable entry files are removed instead of failing the sweep
- TTL takes a Go duration string: `90s`, `10m`, `2h`

## Usage

    go build -o rescache .
    ./rescach -dir cache -ttl 10m put -method GET -url /api/logs -body '{"page":1}'
    ./rescach -dir cache -ttl 10m get -method GET -url /api/logs -body '{"page":1}'
    ./rescach -dir cache -ttl 10m stats
    ./rescach -dir cache prune

`get` prints the stored body and exits 3 on a miss, so shell callers can branch
on it without parsing output.

## Limits

No size-based eviction, no HTTP front end, no cross-process locking. Two
writers racing on the same key end up with whichever rename lands last.

## Tests

    go test ./...
