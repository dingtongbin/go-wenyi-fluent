# AGENTS.md

This is the public entry point for AI agents and automation working on
go-wenyi-fluent. The project allows and encourages AI development. AI agents
may author code, tests, documentation and review; authorship does not grant
merge or release authority.

Local development instructions may be supplied out-of-band by the operator.
They are not part of the public repository, do not override the documents
below, and must not be presented to contributors as project rules.

## Read order

1. `GOVERNANCE.md` - roles, decision making and escalation.
2. `AI_POLICY.md` - AI authorship and the three mandatory merge gates.
3. `CONTRIBUTING.md` - contribution, build, test and pull-request process.
4. `MAINTAINERS.md` - current maintainers and areas of responsibility.
5. `RELEASES.md` - versioning, compatibility and release policy.
6. `SECURITY.md` and `CODE_OF_CONDUCT.md` - private reporting channels.
7. `README.md` and `SUPPORT.md` - public kit scope, design sources and support.
8. `docs/fluent-design.md`, `go.mod`, the test sections in `README.md` and the
   touched Go packages.

## Merge gates for AI-authored or AI-assisted work

A change may merge only after all three gates pass:

1. **Full acceptance** - every applicable registered test, formatting/vet check
   and visual evidence artifact passes. Skipped, weakened or demo-only
   evidence is not a pass.
2. **Cross-AI verification** - an independent AI reviewer using a different
   agent, model or session reproduces the work and publishes its own evidence.
3. **Real-device testing** - the affected physical platform is exercised;
   emulators, headless software rendering and CI-only runs do not count.

The merging maintainer records the evidence bundle. If a gate cannot be
satisfied, the pull request is blocked. See `AI_POLICY.md` for the required
bundle and prohibited shortcuts.

## Public invariants

- go-wenyi-fluent is an external component kit built only on the public
  `github.com/dingtongbin/go-wenyi/pkg/wenyi` API. Never import `internal/cabi`
  or private wenyi headers and never call raw C ABI symbols directly from the
  kit.
- All scene, layout, paint, event, commit, window and application-runtime
  mechanics are owned by the native wenyi library and the `go-wenyi` binding.
  Do not implement a second state graph, router, scheduler or component
  runtime in this repository.
- Keep `Design`/`Palette`/`Metrics` values explicit per `Kit`; do not add a
  `Theme`, theme tokens, theme scopes, ambient design state or package-global
  registry.
- Fluent 2 / WinUI 3 token and geometry reference values must stay traceable to
  `pkg/fluent/testdata/` and `docs/fluent-design.md`; document every divergence
  from the public wenyi core behavior instead of hiding it in a demo.
- Desktop code remains pure Go (`CGO_ENABLED=0`) and relies on `go-wenyi`
  (`purego`) to load the native wenyi library.
- Do not bundle Microsoft font binaries or third-party icon assets.
- Public Go API, token or geometry changes require tests, documentation and a
  compatibility decision.
- Visual, focus, input, overlay and geometry changes require deterministic
  pixel/tree tests at the affected display scales; never weaken tolerances,
  budgets or assertions to make a change pass.
- Examples and gallery tests are capability probes over public APIs; do not
  add private access or local framework workarounds. Fixes belong in the owning
  core or kit layer.
- All code comments are English. Go files carry the Apache-2.0 SPDX identifier.
- Do not claim a gate passed without the command, exit code and artifact.
- Do not open a public issue for a vulnerability or conduct report; follow
  `SECURITY.md` and `CODE_OF_CONDUCT.md`.

## Where things live

```text
pkg/fluent/                  public package fluent: design, palettes, metrics,
                             components, runtime composition helpers and tests
pkg/fluent/testdata/         resolved Fluent 2 / WinUI 3 reference fixtures
docs/                        Fluent 2 fidelity notes and gallery documentation
examples/fluent-gallery/     runtime-driven gallery and headless tests
artifacts/                   ignored local captures, trees and build outputs
```

## Build and test commands

```powershell
$env:CGO_ENABLED = "0"
$env:WENYI_LIBRARY = "D:\code\wenyi\build\shared\libwenyi.dll"
$env:PATH = "D:\code\wenyi\build\shared;" + $env:PATH
gofmt -l .
go vet ./...
go test -count=1 ./...
```

Do not report an unrun or unavailable check as passed.
