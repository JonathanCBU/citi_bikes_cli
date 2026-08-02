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

## Architecture

```mermaid
graph TD
  subgraph External
    GBFS[GBFS API<br/>gbfs.lyft.com]
    Redis[(Redis)]
  end

  subgraph cmd [cmd — two binaries]
    bcli[cmd/bcli]
    pollerbin[cmd/poller]
  end

  subgraph internal
    api[internal/api<br/>+ dto]
    station[internal/station<br/>Info/Status/StationManager]
    cache[internal/cache<br/>CacheClient]
    pollerpkg[internal/poller<br/>Poller]
    tui[internal/cli/tui<br/>App/Table/Cards]
    feeds[internal/cli/feeds]
    conf[internal/conf]
    geo[internal/geo]
  end

  bcli --> feeds
  bcli --> tui
  tui --> cache
  tui --> station
  tui --> conf

  pollerbin --> api
  pollerbin --> cache
  pollerbin --> station
  pollerbin --> pollerpkg
  pollerpkg --> api
  pollerpkg --> cache
  pollerpkg --> station

  station --> geo
  api --> GBFS
  cache --> Redis
```

## Roadmap

Planned features, each pairing a core CLI improvement with a technology to learn:

3. **Kafka** — poller diffs each cycle against the last snapshot and publishes per-station change events to a topic; new TUI tab/consumer shows a live event feed.
4. **MongoDB (NoSQL)** — durable sink for the Kafka event stream; enables historical queries (availability over time, volatility by station) via the aggregation pipeline.
