[PLANS]

- 2026-07-14T19:14:19+03:00 [USER] Build the TEG graph-visualization schedule incrementally; current focus is converting TEG train paths into `[]models.Turn` while keeping train identities stable.

[DECISIONS]

- 2026-07-14T19:14:19+03:00 [USER] Go should own graph/schedule preparation; browser JavaScript should perform only necessary WebGL adaptation and interaction work.
- 2026-07-14T19:14:19+03:00 [USER] TEG and default scheduling should converge on `[]models.Turn` before shared text and animation output.

[PROGRESS]

- 2026-07-14T19:14:19+03:00 [CODE] Added a diagnostic `TestTEGTurnsPrint` fixture with a start wait, a station wait, and unequal TEG path lengths; it prints the complete turn slice and each turn.
- 2026-07-14T20:09:14+03:00 [CODE] Superseded the diagnostic paths so no intermediate station contains more than one train in any time layer; start and end remain unrestricted.
- 2026-07-14T20:11:01+03:00 [CODE] Superseded the synthetic diagnostic fixture with the four-train, six-turn network and expected schedule documented in `data/1_test.txt`.

[DISCOVERIES]

- 2026-07-14T19:14:19+03:00 [CODE] Each extracted TEG path begins with the start station at time layer 0; output turn 1 therefore reads path index 1.
- 2026-07-14T19:14:19+03:00 [CODE] Existing TEG path indexing represents turns correctly while graph move costs remain one; weighted TEG moves would need preserved time-layer information.

[OUTCOMES]

- 2026-07-14T19:14:19+03:00 [CODE] Diagnostic test is available for iterating on `TEGTurns`; behavioral assertions remain intentionally unset while output shape is being explored.
