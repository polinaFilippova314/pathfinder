# Continuity

## [PLANS]
- 2026-07-09T18:51:01+03:00 [USER] Investigate `data/test_hard.txt` and find or construct a test case where the Dinic-to-MCMF make-time sweep from 1 to maxflow returns the wrong result while the TEG implementation returns the right result.

## [DECISIONS]
- 2026-07-09T18:51:01+03:00 [ASSUMPTION] Treat this turn as read-heavy/debugging first; only make code or fixture edits if needed to prove the counterexample.

## [PROGRESS]
- 2026-07-09T18:51:01+03:00 [TOOL] Existing required `.agent/CONTINUITY.md` was missing at task start; recreated it.

## [DISCOVERIES]
- 2026-07-09T19:09:16+03:00 [TOOL] data/test_hard.txt is 0 bytes; no existing fixture content is present there.
- 2026-07-09T19:09:16+03:00 [TOOL] Existing data/test_hard_reroute.txt and data/test_hard_timing.txt both produced matching MCMF and TEG minimum turn counts (6 and 9, respectively).
- 2026-07-09T19:09:16+03:00 [TOOL] Temporary random search sampled 4-12 node unit-capacity graphs, 500 samples per size, train counts 2/3/4/5/8/13/21/34/55; no case found where TEG finished earlier than the MCMF make-time sweep.
- 2026-07-09T19:19:02+03:00 [ASSUMPTION] The suspected min-total-path-length vs completion-time mismatch cannot break the current sweep by itself: any path set finishing by horizon T has an active subset of paths with length <= T, and the MCMF result for that active subset size has no greater total length, so it also finishes by T under MinimumFinishTime.
- 2026-07-09T19:33:00+03:00 [ASSUMPTION] For one million trains, path lengths [1,10] and [6,6] both finish at turn 500005; [1,10] is not worse. The remaining plausible mismatch class is implementation/model disagreement, not fixed-count total-length vs completion-time.

## [OUTCOMES]
- 2026-07-09T19:09:16+03:00 [TOOL] No counterexample was found in this pass; go test ./... passes after removing temporary search harnesses.
