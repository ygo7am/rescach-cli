# rescach-cli

Cache HTTP JSON responses on disk so repeated requests inside a short window
skip the upstream call.

## Usage

    go build -o rescache .
    ./rescach -dir cache -ttl 10m stats
