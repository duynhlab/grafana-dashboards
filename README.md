# Grafana Observability as Code

Typed Grafana dashboards written in Go with the
[Grafana Foundation SDK](https://github.com/grafana/grafana-foundation-sdk),
generated into Grafana Operator resources and shipped to the cluster as one
OCI artifact.

| | |
|---|---|
| **Dashboard model** | Dashboard v2 (`dashboard.grafana.app/v2`), so **Grafana 13 or newer**; 12.0 and 12.1 serve no higher than `v2alpha1` |
| **Delivery** | `GrafanaManifest` CRs, published to `ghcr.io/duynhlab/grafana-dashboards-as-code`, applied by Flux |
| **Inventory** | 19 dashboards · 6 folders; alerts are VMAlert's, read onto 12 boards |
| **Toolchain** | Go `1.27.1` (`go.mod`), Foundation SDK `v0.0.22` |
| **Tested against** | Grafana `13.3.2` on Grafana Operator `5.26.0` in Kind (`make e2e-kind`) |
| **Quality gates** | golangci-lint, 90% coverage, byte-identical regeneration, read-back of every board |
| **Latest release** | tag `v0.10.0` (there are no GitHub Releases; tags are the versions) |
| **Consumer** | [`duynhlab/homelab`](https://github.com/duynhlab/homelab), pinned to `semver: "0.10.0"` |

## Contents

- [Architecture](#architecture) · [Catalog](#catalog)
- [Requirements](#requirements) · [Make targets](#make-targets)
- [Repository layout](#repository-layout) · [Development](#development)
- [Kubernetes delivery](#kubernetes-delivery) · [Testing](#testing)
- [CI and publishing](#ci-and-publishing) · [Consumers](#consumers)
- [Agent configuration](#agent-configuration)

## Architecture

```mermaid
flowchart LR
  subgraph src["Go source — the source of truth"]
    std["internal/standards<br/>folders · domains · datasource"]
    q["internal/queries/prometheus<br/>PromQL by domain"]
    p["internal/panels<br/>visualization builders"]
    d["internal/dashboards/&lt;domain&gt;"]
    r["internal/registry<br/>dashboards.go"]
    std --> d
    q --> d
    p --> d
    d --> r
  end
  gen["cmd/generate<br/>(internal/generate)"]
  out1[("generated/<br/>specs — the review surface")]
  out2[("deploy/folders · deploy/dashboards<br/>Grafana Operator CRs")]
  oci[("GHCR OCI artifact<br/>grafana-dashboards-as-code")]
  flux["Flux<br/>two Kustomizations"]
  op["Grafana Operator"]
  g["Grafana 13"]
  r --> gen --> out1
  gen --> out2 --> oci --> flux --> op --> g
```

Everything under `internal/` is hand-written. `generated/` and `deploy/` are
reproducible generator output: never edit them by hand. CI regenerates and fails
on any difference.

## Catalog

The repository generates **19 dashboards across 6 folders**. It defines no alert
rule: alerts are evaluated and routed by VMAlert in homelab, and twelve boards
show the ones firing. The full inventory — every board with its folder, UID,
element count and purpose, and the folder membership — lives in
[`DASHBOARD.md`](DASHBOARD.md). It is kept in step with `internal/registry/`
whenever a resource is added, removed, or renamed.

## Requirements

| Tool | Version | Needed for |
|---|---|---|
| Go | as in `go.mod` (`1.27.5`) | everything |
| golangci-lint | v2, as in `check.yml` (`v2.14.0`) | `make lint` |
| Grafana | 13 or newer | serving `dashboard.grafana.app/v2` |
| Grafana Operator | 5.x (tested on `5.26.0`) | applying the CRs |
| Flux CLI | 2.x | publishing the OCI artifact |
| Kind, kubectl, Helm, python3 | recent | `make e2e-kind` |

## Make targets

| Target | What it does |
|---|---|
| `make generate` | Runs `cmd/generate`: writes `generated/` and `deploy/` from the registries |
| `make test` | `go test ./...` |
| `make coverage` | Repository-wide coverage with a **90%** gate. Profiles are merged per block (highest count wins), so the figure does not swing with the test cache |
| `make fmt` | `gofmt -w .` |
| `make lint` | golangci-lint with `.golangci.yml` (formatting, `go vet`, errcheck, gosec and more) |
| `make generated-check` | Regenerates and fails if `generated/` or `deploy/` changed |
| `make validate` | `lint` + `coverage` + `generated-check` — **the definition of done** |
| `make e2e-kind` | The Kind smoke test (see [Testing](#testing)); needs Docker |

The everyday loop:

```bash
make generate        # after editing internal/
make validate        # before every commit
make e2e-kind        # before a release, or after touching delivery
```

## Repository layout

```text
cmd/generate/              entry point of the generator
internal/
  standards/               folders, domains, the datasource, time settings
  queries/prometheus/      PromQL by domain
  panels/                  reusable visualization builders
  dashboards/<domain>/     dashboard composition: gateway, kubernetes, microservices,
                           observability, platform, postgres
  registry/                dashboards.go — what gets generated
  generate/                the deterministic renderer
generated/
  dashboards/<domain>/     Dashboard v2 specs and manifests (review surface)
deploy/
  folders/                 wave 1: one GrafanaManifest per folder
  dashboards/              wave 2: one GrafanaManifest per dashboard
  kustomization.yaml       both waves, for a single apply
test/
  dashboards/              cross-resource contract tests
  e2e/kind/                the Grafana Operator smoke test
dashboard/                 two hand-made boards homelab still fetches by raw URL
  redis/redis.json             (GrafanaDashboard "redis")
  postgresql/cloudnative-pg-cluster.json   (GrafanaDashboard "cloudnative-pg")
.github/                   workflows/as-code.yml, dependabot.yml
.agents/skills/            the project Agent Skill (see below)
AGENTS.md                  repository-wide agent instructions
DASHBOARD.md               the board and folder catalog
CHANGELOG.md               notable changes per release
```

> **Do not move or rename the two files under `dashboard/`.** homelab reads them
> from `main` by raw URL, so a rename breaks both boards on the next resync.

## Development

### Add a dashboard

1. Add or reuse queries under `internal/queries/prometheus/<domain>/`.
2. Compose panels and rows under `internal/dashboards/<domain>/`.
3. Register it in `internal/registry/dashboards.go` with its `Domain` (required)
   and its folder.
4. When homelab has VMAlert rules for what the board shows, open it with them:
   an `alert_matchers.go` constant, `panels.FiringAlertsAnnotation`,
   `panels.ActiveAlertsTable` and `panels.FiringAlertsRow` (see *Alerts*).
5. Run `make validate` and commit the regenerated `generated/` and `deploy/`.

### Alerts

Alert rules live in homelab (`kubernetes/infra/configs/observability/metrics/prometheusrules/`),
where VMAlert evaluates them and VMAlertmanager routes them. This repository
defines none, and the generator emits no `GrafanaAlertRuleGroup`: a rule here
would be a second evaluator with no route.

A board shows its rules from the `ALERTS` / `ALERTS_FOR_STATE` series VMAlert
remote-writes to VictoriaMetrics, selected by `alertname` prefix in the domain's
`alert_matchers.go`. A rule renamed in homelab drops off its board without
failing a test here; re-read the names when rules change.

### Add a domain

1. Add a `Domain*` constant in `internal/standards/domains.go`.
2. Add or reuse its folder in `internal/standards/folders.go`. A domain is not a
   folder: the `postgres` domain's six boards land in the `Databases` folder, so
   neither name is derived from the other.
3. Register resources with them. The generator discovers folders from the
   registries, so `cmd/generate` does not change.

## Kubernetes delivery

`kubectl kustomize deploy/` renders the whole bundle:

| Resource | One per | Applies |
|---|---|---|
| `GrafanaManifest` → `folder.grafana.app/v1` `Folder` | folder | wave 1, `deploy/folders/` |
| `GrafanaManifest` → `dashboard.grafana.app/v2` `Dashboard` | dashboard | wave 2, `deploy/dashboards/` |

### Why `GrafanaManifest` and not `GrafanaDashboard`

`GrafanaDashboard` always posts through the legacy `/api/dashboards/db`
envelope; its content sources (`oci`, `url`, `configMapRef`, `json`,
`grafanaCom`, `jsonnet`) only change how the bytes arrive. A Dashboard v2 payload
is refused either way: the bare spec returns `400 dashboard appears to be in v2
format`, and the wrapped object that error asks for returns `400 The k8s style
dashboard must not include an id on the root element`. The operator sets an `id`
on every model before posting, so that cannot be fixed from this side. Since
operator 5.26.0 it no longer gets that far: a `GrafanaDashboard` whose model has
a root `apiVersion` or `kind` is marked `InvalidSpec` before any Grafana call.

`GrafanaManifest` applies its payload with a discovery-based dynamic client
against `/apis`, the protocol the schema speaks. The trade-off is that it has no
content sources: each spec is inlined, so one object is bounded by the etcd limit
of about 1 MiB.

### Two waves

A dashboard whose `grafana.app/folder` names a folder that does not exist yet
fails, then waits for the operator's next resync — long enough for a Flux wave to
time out red. Ordering inside one kustomization does not help, because kustomize
order is not apply order across independent controllers. So the folders apply
first:

```mermaid
flowchart LR
  art[("OCI artifact<br/>root = deploy/")]
  k1["Kustomization 1<br/>path ./folders"]
  k2["Kustomization 2<br/>path ./dashboards<br/>dependsOn: Kustomization 1"]
  g["Grafana"]
  art --> k1 --> g
  art --> k2 --> g
  k1 -. "Ready first" .-> k2
```

Paths are relative to the artifact, whose root is `deploy/`. Both Kustomizations
need `healthCheckExprs` on the `ManifestSynchronized` condition (with
`observedGeneration`), because `GrafanaManifest` does not report the `Ready`
condition kstatus expects.

## Testing

| Layer | Command | What it proves |
|---|---|---|
| Unit and contract tests | `make test` | Builders, queries and cross-resource invariants (e.g. every listed board opens with its firing alerts) |
| Coverage | `make coverage` | At least 90% of statements, measured over the whole module |
| Determinism | `make generated-check` | Regeneration is byte-identical to what is committed |
| End to end | `make e2e-kind` | The bundle works on a real Grafana Operator |

`make e2e-kind` creates a Kind cluster, installs Grafana Operator `5.26.0` and
Grafana `13.3.2`, applies `deploy/folders` and then `deploy/dashboards`, and
waits for every `GrafanaManifest` to report `ManifestSynchronized`. It then
**reads every board back** through
`/apis/dashboard.grafana.app/v2/namespaces/default/dashboards/<uid>` and compares
the title and element count with the generated spec. The read-back is the real
test: Grafana 12.0's legacy save path accepts nearly arbitrary JSON and still
reports a synchronized condition, so a CR condition alone proves nothing. The
expected set comes from `deploy/`, so a newly registered board is covered with
no test change.

## CI and publishing

`.github/workflows/as-code.yml` runs on pull requests to `main`, pushes to
`main`, and `v*` tags.

| Job | Runs on | Checks |
|---|---|---|
| `check` | every run | shared `check.yml`: golangci-lint with `.golangci.yml`, 90% coverage (`make coverage`) |
| `security` | every run | shared `security.yml`: `govulncheck` |
| `gitleaks` | every run | shared `gitleaks.yml`; `.gitleaksignore` lists the e2e's throwaway Grafana login |
| `generated` | every run | regeneration diff, `kustomize build` of `deploy`, `deploy/folders` and `deploy/dashboards` (no `GrafanaDashboard` may appear), one CR per generated spec |
| `sonar` | pull requests and `main` | SonarQube Cloud analysis with the merged coverage profile from `check` |
| `e2e-kind` | every run | `make e2e-kind`'s script |
| `publish-oci` | pushes only (`main`, tags) | pushes `deploy/` as a reproducible Flux OCI artifact |

Tags on `ghcr.io/duynhlab/grafana-dashboards-as-code`:

| Tag | Moves on | Use |
|---|---|---|
| `vX.Y.Z` | a `vX.Y.Z` git tag | **pin this** |
| `sha-<7-char sha>` | each push to `main` | an exact build of `main` |
| `latest` | every push to `main` and every tag | inspection only, never pin |

`generated/dashboards/` is not published separately. `GrafanaManifest` cannot
fetch content, so nothing would pull it; the specs stay committed as the review
surface.

## Consumers

| Consumer | Object | Reads |
|---|---|---|
| homelab | `OCIRepository` `grafana-dashboards-as-code-oci` | this artifact, `semver: "0.10.0"` |
| homelab | `Kustomization` `grafana-dashboards-as-code-folders-local` | `./folders`, health-checked on the six folder manifests |
| homelab | `Kustomization` `grafana-dashboards-as-code-dashboards-local` | `./dashboards`, `dependsOn` the folders wave, health-checked on all 19 boards |
| homelab | `GrafanaDashboard` `redis`, `cloudnative-pg` | `dashboard/redis/redis.json` and `dashboard/postgresql/cloudnative-pg-cluster.json` by raw URL on `main` |

All 19 boards reach the cluster only through this artifact. Historically,
`microservices-monitoring-001-otel` and `business-otel` were also served by the
`duynhlab/helm-charts` `grafana-dashboards` chart; homelab removed those
`configMapRef` dashboards when it moved to this artifact (homelab #1085), and the
two must never be active against one Grafana at the same time, because their UIDs
collide.

## Agent configuration

The project Agent Skill lives in
[`.agents/skills/grafana-foundation-sdk/`](.agents/skills/grafana-foundation-sdk/SKILL.md),
in the [Agent Skills](https://agentskills.io) format. It holds the architecture,
domain, alerting, testing, CI/CD, end-to-end and multi-agent conventions of this
repository. `.agents/skills/` is the canonical location (OpenAI Codex reads it
natively); `.claude/skills/grafana-foundation-sdk` is a symlink to it.
[`AGENTS.md`](AGENTS.md) holds the repository-wide instructions, and `CLAUDE.md`
imports it.
