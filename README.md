# stations-pathfinder

A command-line train routing system that finds the most efficient paths to move trains between stations, built in Go.

## Overview

The program reads a network map of train stations and connections, then calculates the optimal schedule to move a given number of trains from a start station to an end station in the minimum number of turns.

It supports multiple pathfinding algorithms and includes an optional web visualizer with animated graph display.

## Installation

```bash
git clone https://github.com/polinaFilippova314/pathfinder.git
cd pathfinder

```

## Usage

### CLI mode

```bash
go run . [path to network map] [start station] [end station] [number of trains]
```

Example:

```bash
go run . data/network.txt waterloo st_pancras 4
```

Output:

```
T1-victoria T2-euston
T1-st_pancras T2-st_pancras T3-victoria T4-euston
T3-st_pancras T4-st_pancras
```

### Flags

| Flag | Alias | Description |
|------|-------|-------------|
| `--web` | `-w`, `--server` | Launch web visualizer |

### Web visualizer

```bash
go run . --web
```

Opens at `http://localhost:8080`. Select a network map, start and end stations, number of trains, and a pathfinding algorithm. The visualizer animates train movements on the graph.

## Network map format

```
stations:
waterloo,3,1
victoria,6,7
euston,11,23
st_pancras,5,15

connections:
waterloo-victoria
waterloo-euston
euston-st_pancras
victoria-st_pancras
```

- Station names: lowercase letters, numbers, and underscores only
- Coordinates are positive integers used by the coordinate-based graph view
- Connections are bidirectional
- Every connection has traversal cost 1; coordinates do not affect routing or scheduling
- Comments start with `#`
- Blank lines and extra whitespace are ignored

## Pathfinding algorithms

| Mode | Algorithm | Description |
|------|-----------|-------------|
| `greedy bfs` | greedy BFS | Node-disjoint paths via repeated BFS with shared edge tracking 
| `dinic` | Dinic | Max-flow using Dinic's algorithm with node-splitting |
| `mcmf` | Min-Cost Max-Flow | Optimal flow with cost minimization |
| `teg` | Time-Expanded Graph | Models time as a dimension for optimal scheduling |

## Error handling

The program reports errors to stderr and exits gracefully for:

- Invalid number of arguments
- Missing or non-existent stations
- Start and end station are the same
- No path between stations
- Duplicate stations or connections
- Invalid station names or coordinates
- Invalid number of trains

## Testing

### Acceptance tests

Acceptance tests run the compiled binary end-to-end against network map files in `data/` and verify correctness and error handling.

```bash
go test ./acceptance_test/... -v
```

The test suite:
- Builds the binary automatically before running
- Checks that valid inputs produce a schedule within the expected number of turns
- Checks that invalid inputs (wrong arguments, missing stations, no path, invalid map files) produce errors with non-zero exit code
- Cleans up the binary after tests complete

**`TestAcceptanceErrors`** — verifies that invalid inputs produce a non-zero exit code and an `Error:` message in stderr. Covers:

- No arguments or too few/many arguments
- Invalid number of trains (negative, non-integer)
- Non-existent start or end station
- Start and end station are the same
- No path between stations
- Invalid map files (negative coordinates, duplicate names, invalid station names, missing sections, too many stations)
- 
## Bonus features

- **Web visualizer** — animated graph with train movements, launched with `--web`
- **Two graph layouts** — switch between normalized path layers and the map's station coordinates
- **Multiple algorithms** — benchmark and compare BFS, Dinic, MCMF, and TEG approaches
- **Graceful shutdown** — web server waits for in-flight requests before exiting on SIGTERM
