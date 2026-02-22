# LoopHorizon Implementation Plan

## Planning Principles

1. Build a thin vertical slice first, then deepen capabilities.
2. Keep each milestone independently testable and demoable.
3. Prioritize determinism, safety, and auditability over optimization sophistication.

## Milestone 0: Project Scaffold

Goal: create a runnable CLI skeleton and repository structure.

Deliverables:
1. Go module initialized with CLI entrypoint.
2. Basic command layout (`run`, `report`, `version`).
3. Config model for repo path/url, test command, benchmark command, goal, max iterations.
4. Structured logging setup.

Definition of done:
1. `loophorizon run --help` works.
2. Config loads from flags and a config file.
3. Build and unit tests pass in CI/local.

## Milestone 1: Baseline Runner (First Vertical Slice)

Goal: execute tests and benchmarks in an isolated workspace and produce baseline artifacts.

Deliverables:
1. Workspace manager:
2. Clone local or remote repo to a run directory.
3. Clean reset support for repeated runs.
4. Command runner with timeouts and captured stdout/stderr.
5. Baseline step:
6. Execute test command (must pass).
7. Execute benchmark command.
8. Parse/store benchmark output (initially raw + simple numeric parser).
9. Baseline report output in JSON + Markdown.

Definition of done:
1. End-to-end command produces `artifacts/<run-id>/baseline.json` and `baseline.md`.
2. Run fails safely if tests fail.
3. Re-running does not mutate the source repository.

## Milestone 2: Iteration Loop (Manual Candidate Patch)

Goal: support one optimization loop with accept/reject logic using provided patches.

Deliverables:
1. Iteration state model (`attempted`, `accepted`, `rejected`, reason).
2. Patch application inside workspace.
3. Validation flow: tests -> benchmarks -> compare to baseline.
4. Acceptance policy:
5. Tests must pass.
6. Performance must improve vs baseline within configured tolerance.
7. Iteration log persisted per attempt.

Definition of done:
1. Single run can process N patch attempts from an input directory.
2. Accepted/rejected decisions are visible in `iterations.json` and `iterations.md`.
3. Final summary includes best accepted delta.

## Milestone 3: Profiling + Hotspot Extraction

Goal: add profiling evidence to guide candidate generation.

Deliverables:
1. Profiler interface and one language adapter for MVP.
2. CPU profile capture and basic hotspot extraction.
3. Hotspot summary integrated into reports.

Definition of done:
1. Profiling can be toggled on/off in config.
2. Report lists top hotspots and links profile artifacts.

## Milestone 4: Reporter Consolidation

Goal: produce a full audit trail and final run report.

Deliverables:
1. Unified run report (`run.json` + `run.md`) including:
2. Inputs/config snapshot.
3. Baseline metrics.
4. Per-iteration decisions and deltas.
5. Final outcome vs goal.
6. Repro command snippets.

Definition of done:
1. A completed run is auditable without reading logs.
2. Report includes enough data to reproduce benchmark decisions.

## Execution Order (Immediate Next Steps)

1. Implement Milestone 0 scaffold.
2. Implement Milestone 1 baseline runner end-to-end.
3. Add integration test for baseline runner using a small sample repo fixture.
4. Demo baseline artifacts and lock artifact schema before iteration loop work.

## Risks and Early Mitigations

1. Benchmark outputs vary widely:
2. Start with raw capture + pluggable parser interface.
3. Non-deterministic benchmark noise:
4. Support repeated runs and median aggregation early.
5. Long-running or hanging commands:
6. Enforce per-command timeout and cancellation.
7. Unsafe workspace mutations:
8. Isolate all execution under per-run directories only.
