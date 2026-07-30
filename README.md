# citi_bike_cli

A CLI + TUI for browsing live Citi Bike (GBFS) station data — availability, capacity, and favorites — from the terminal.

## Configuration File

`$HOME/.config/bcli/bcli.toml` example

```toml
# Card Collections
favorites = [
  "MacDougal St & Prince St",
  "W Broadway & Spring St",
  "6 Ave & Broome St",
]
```

## Features

- **`feeds`** — list available GBFS auto-discovery feeds and versions.
- **`stations`** — query station info/status from the command line, filterable by NYC neighborhood zone.
- **`tui`** — interactive k9s-style terminal UI:
  - Status bar showing last-updated time.
  - **All Stations** tab: sortable, resizable table of every station (name, capacity, bikes/e-bikes available).
  - **Favorites** tab: card-grid view of a configured subset of stations.
  - Live search (`/`) with substring filtering by station name.
  - Manual refresh (`r`) re-fetches and re-renders in place.

## Usage

```bash
go run . feeds
go run . stations --zone soho
go run . tui
```

## Requirements

- Go 1.22+
- Network access to `gbfs.lyft.com`

## Roadmap

Planned features, each pairing a core CLI improvement with a technology to learn:

1. **Terraform** — define local dev infra (Redis, Kafka/Redpanda) as code via the Docker provider.
2. **Redis** — background poller service: concurrent goroutine fetch of info/status feeds, cached in Redis on each feed's own TTL, so the TUI reads from cache instead of blocking on HTTP.
3. **Kafka** — poller diffs each cycle against the last snapshot and publishes per-station change events to a topic; new TUI tab/consumer shows a live event feed.
4. **MongoDB (NoSQL)** — durable sink for the Kafka event stream; enables historical queries (availability over time, volatility by station) via the aggregation pipeline.
