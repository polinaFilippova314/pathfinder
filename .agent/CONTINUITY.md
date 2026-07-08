# Continuity

## [PLANS]
- 2026-07-08T21:26:00+03:00 [USER] Generate a benchmark where min-cost max-flow and time-expanded graph produce different results, with min-cost max-flow missing the exact optimum.
- 2026-07-08T21:13:28+03:00 [USER] Generate adversarial benchmark files named like test_hard that make naive/non-exact path searches miss the optimal solution.
- 2026-07-08T20:34:17+03:00 [USER] Add clear simple unit tests for graph, pathfinder, and parser functions that could use coverage; create missing test files as needed.
- 2026-07-08T19:53:07+03:00 [USER] Implement the naming audit recommendations in place, choosing the first suggestion where alternatives were offered and updating all references.
- 2026-07-03T16:51:08+03:00 [USER] Generate `data/network_benchmark3_text.txt` with 10,000 stations (`Start`, `End`, and 9,998 generated stations) and all 49,995,000 undirected station pairs exactly once.
- 2026-07-03T17:16:06+03:00 [USER] Generate `data/network_benchmark4_test.txt` as a 10,000-station string-of-beads benchmark with 5 concurrently usable paths from `Start` to `End`.

## [DECISIONS]
- 2026-07-08T20:34:17+03:00 [CODE] Treat current TrainCount/Capacity split and unit source/end entry behavior as the source of truth for tests; no production code changes were made for this test task.
- 2026-07-08T19:53:07+03:00 [USER] File renames must be in-place filename renames, not directory moves.
- 2026-07-08T19:53:07+03:00 [CODE] Expanded algorithm acronyms in API names: `PekkoFind` -> `FindPaths`, `MCMF` -> `FindMinCostMaxFlowPaths`, and `TEG` -> time-expanded graph naming.
- 2026-07-03T16:51:08+03:00 [ASSUMPTION] Place `network_benchmark3_text.txt` under `data/` because existing network benchmark files live there.
- 2026-07-03T16:51:08+03:00 [ASSUMPTION] Use concise generated station names to reduce artifact size while preserving the requested graph shape.
- 2026-07-03T17:16:06+03:00 [CODE] `network_benchmark4_test.txt` uses 50 beads of 200 stations; each bead is internally complete, and each neighboring bead pair has exactly 5 bridge edges.
- 2026-07-03T17:18:15+03:00 [USER] Future benchmark connection design should allow pruning to run normally and account for the rule that only stations reachable from both `Start` and `End` survive.

## [PROGRESS]
- 2026-07-08T21:26:00+03:00 [TOOL] Created data/test_hard_mcmf_vs_teg.txt: static max-flow pair lengths [5 6] conflicts with reusable length-4 temporal route.
- 2026-07-08T21:13:28+03:00 [TOOL] Created data/test_hard.txt, data/test_hard_reroute.txt, and data/test_hard_timing.txt with documented start/end/trains/turns and adversarial topology comments.
- 2026-07-08T20:34:17+03:00 [TOOL] Added parser/parser_test.go and pathfinder/flow_test.go; expanded graph/graph_test.go for initialization, finalization, pruning, helper validation, parser, flow, min-cost flow, priority queue, horizon, and time-expanded graph behavior.
- 2026-07-08T19:53:07+03:00 [TOOL] Renamed Go files to lowercase snake case in place and updated references across source and tests.
- 2026-07-08T19:53:07+03:00 [TOOL] `rg` scan found no remaining old audited names such as `Pekko`, `MCMF`, `TEG`, `GraphEdges`, `Adjacent`, `OCap`, `Cap`, or `Rev` outside `data/`.
- 2026-07-03T16:51:08+03:00 [TOOL] Confirmed `.agent/CONTINUITY.md` was missing at task start.
- 2026-07-03T16:55:24+03:00 [TOOL] Generated `data/network_benchmark3_text.txt` with 10,000 stations and 49,995,000 connection lines.
- 2026-07-03T16:55:24+03:00 [TOOL] Removed temporary Go generator and verifier files after use.
- 2026-07-03T17:16:06+03:00 [TOOL] Generated `data/network_benchmark4_test.txt` with 10,000 stations, 995,000 internal bead edges, and 245 bridge edges.
- 2026-07-03T17:16:06+03:00 [TOOL] Removed temporary Go generator and verifier files after use.

## [DISCOVERIES]
- 2026-07-08T21:26:00+03:00 [TOOL] Smoke run go run . data/test_hard_mcmf_vs_teg.txt s z 2 produced min-cost max-flow 6 turns with path lengths [5 6], while TEG produced 5 turns with path lengths [4 4].
- 2026-07-08T21:13:28+03:00 [TOOL] Smoke runs confirmed min-cost outputs: test_hard path lengths [3 4 6] turns 7; test_hard_reroute [3 3] turns 6; test_hard_timing [4 5] turns 9.
- 2026-07-08T20:34:17+03:00 [TOOL] Baseline go test ./... initially failed on stale graph expectations: start/end now use models.InfiniteCapacity, and disconnected adjacency is an empty initialized slice rather than nil.
- 2026-07-08T20:34:17+03:00 [TOOL] Current pathfinder APIs use models.TrainCount for FindPaths, calculateHorizon, and time-expanded solving; buildTimeExpandedGraph currently uses unit source/end entry capacity.
- 2026-07-08T19:53:07+03:00 [TOOL] `go test ./...` compiles renamed code but graph tests fail on pre-existing behavioral expectations: start/end capacity is `MaxUint32` and disconnected adjacency is an empty slice, while tests expect capacity `1` and `nil` adjacency.
- 2026-07-03T16:51:08+03:00 [CODE] Existing data files use `stations:` entries as `Name,x,y` and `connections:` entries as `Name-Name`.
- 2026-07-03T16:55:24+03:00 [TOOL] Streaming verifier confirmed exact ordered pair sequence: `verified stations=10000 connections=49995000`.
- 2026-07-03T17:16:06+03:00 [TOOL] Exact sequence verifier confirmed `verified stations=10000 beads=50 beadSize=200 internalEdges=995000 bridgeEdges=245 totalEdges=995245 bottleneckPaths=5`.
- 2026-07-03T17:16:06+03:00 [TOOL] CLI smoke test `go run . data\network_benchmark4_test.txt Start End 5` passed; output included `Maximum number of paths is 5`, `PruneStations: Removed 0 unreachable stations`, `Minimum Horizon 100`, and `Maximum Horizon 100`.

## [OUTCOMES]
- 2026-07-08T21:26:00+03:00 [TOOL] Added data/test_hard_mcmf_vs_teg.txt as a targeted disagreement fixture for MCMF-vs-TEG optimality.
- 2026-07-08T21:13:28+03:00 [TOOL] Added three adversarial benchmark data files for shortest-first, residual-reroute, and tie-order pathfinding failure modes.
- 2026-07-08T20:34:17+03:00 [TOOL] Added focused tests for graph, parser, and pathfinder; gofmt and go test ./... passed.
- 2026-07-08T19:53:07+03:00 [TOOL] Naming cleanup implemented; `gofmt` completed and compile-only verification `go test ./... -run '^$'` passed.
- 2026-07-03T16:55:24+03:00 [TOOL] Created `data/network_benchmark3_text.txt`; no code changes were made outside generated benchmark data and `.agent/CONTINUITY.md`.
- 2026-07-03T17:16:06+03:00 [TOOL] Created `data/network_benchmark4_test.txt`; no source code changes were made.