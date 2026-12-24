# AGENTS.md

Grafana dashboards as Go code (Grafana Foundation SDK, dashboardv2),
rendered by `go run ./cmd/generate` and delivered to Grafana 13 through a Flux OCI
artifact and the Grafana Operator. Alert rules live in homelab for VMAlert; boards
here only read their state, and the bundle ships no Grafana-managed rule.

## Skill

For any dashboard, alert, query, generator, CI, or e2e work, load the project skill
`grafana-foundation-sdk` (canonical copy at `.agents/skills/grafana-foundation-sdk/SKILL.md`,
symlinked into `.claude/skills/`). It holds the workflows, helper
catalogue, metric models, and the contract for splitting work across several agents.

## Commands

```bash
make generate    # render generated/ and deploy/ from Go
make test        # go test ./...
make coverage    # repository-wide coverage, must stay >= 90%
make validate    # golangci-lint + coverage + generate + clean diff; the definition of done
make e2e-kind    # Kind + Grafana Operator smoke test, needs Docker
```

## Invariants

- Go under `internal/` is the source of truth. Never hand-edit `generated/` or `deploy/`.
- `dashboard/` holds only `redis/redis.json` and `postgresql/cloudnative-pg-cluster.json`,
  which homelab fetches by raw URL on `main`. Do not edit, move or rename them; a
  rename breaks those two boards on the next resync.
- Register resources only in `internal/registry/`. Do not change `cmd/generate` for a new
  dashboard or domain.
- Reuse `internal/panels`, `internal/standards`, and existing query constants before
  adding abstractions.
- `make validate` must pass before a change is reported as done. Report its output.
- Layout: each grid row holds one full-width panel (`w` 24) or two half-width
  panels (`w` 12) — never three or more small panels, stat tiles included. Fold a
  strip of related stat tiles into one `panels.StatGroup` and place rows with
  `panels.Stack`. Graphs and tables are at least 8 high; stat, gauge and text
  panels may be shorter. `TestDashboardLayoutRule` in
  `test/dashboards/layout_test.go` enforces this on every registered board.

## Docs

- A new, removed, or renamed dashboard or folder updates `DASHBOARD.md` in the
  same change: its tables, the counts, and the folder membership.
- A user-visible change adds an entry at the top of `[Unreleased]` in
  `CHANGELOG.md`; cutting a tag renames that section to the version and date.
- A version bump (a git tag, the homelab `semver` pin, the "Latest release" row)
  updates those facts in `README.md` in the same change.

## Parallel work

One orchestrator owns the registry, shared helpers, generated output, Makefile, and
workflows. Workers own one dashboard each and only their own query,
dashboard, and test files. See `references/multi-agent.md` in the skill.

## Git

Conventional commits (`feat(as-code): ...`, `fix(e2e): ...`, `docs(skill): ...`).
Branch from `main`, open a pull request; CI runs `make validate` equivalents plus the
Kind e2e.

Never add a `Co-authored-by: Cursor <cursoragent@cursor.com>` trailer (or any
Cursor co-author trailer) to a commit or pull request.
