# Contributing

go-wenyi-fluent is an independent Fluent 2 / WinUI 3 component kit built only
on the public [`github.com/dingtongbin/go-wenyi/pkg/wenyi`](https://github.com/dingtongbin/go-wenyi)
API and the public wenyi C ABI. It does not import private headers, bypass
`go-wenyi`, or implement a second UI runtime.

Release line: **0.1.0**. The primary implemented desktop platform is
**Windows amd64** with `CGO_ENABLED=0`; other platform profiles are not claimed
until the wenyi core, `go-wenyi` and this repository record their own evidence.

## Ways to contribute

- Report a reproducible bug through the issue templates.
- Propose a component, design or API change through the feature-request
  template.
- Improve the kit, gallery, tests or documentation.
- Submit a focused pull request.
- Review pull requests in your area of expertise.
- Report security issues privately through [SECURITY.md](SECURITY.md).
- Report conduct issues privately through [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

For significant public API, token or component architecture changes, open an
issue first. See [GOVERNANCE.md](GOVERNANCE.md) for the decision process.

## Before changing code

1. Read `README.md`, `docs/fluent-design.md`, the touched Go package and the
   relevant public `go-wenyi` APIs.
2. Keep all scene, layout, paint, event, commit and application-runtime
   behavior in the native wenyi library and `go-wenyi`. This repository owns
   component recipes, explicit design values, composition and kit tests only.
3. Do not import `internal/cabi`, private wenyi headers or raw C ABI symbols
   directly, and do not add a second state graph/router/scheduler.
4. Do not add a `Theme`, theme tokens, theme scopes, ambient design state or a
   package-global component registry. Design values stay explicit per `Kit`.
5. Do not add `import "C"` or cgo; desktop stays pure Go and relies on
   `go-wenyi`'s `purego` loader.
6. Do not commit Microsoft font binaries, borrowed icon assets or local
   captures. Third-party token references and their MIT provenance are recorded
   in `pkg/fluent/testdata/README.md` and `NOTICE`.
7. Do not add build outputs, local notes, staged binaries or internal
   development documents to a pull request.
8. Keep comments and documentation in English; all Go source files carry an
   SPDX Apache-2.0 identifier.

## Build and test

Desktop tests run with `CGO_ENABLED=0` against a built `libwenyi` shared
library and its sibling DLLs (`SDL3.dll`, `libfreetype-6.dll`,
`libharfbuzz-0.dll` on Windows):

```powershell
$env:CGO_ENABLED = "0"
$env:WENYI_LIBRARY = "D:\code\wenyi\build\shared\libwenyi.dll"
$env:PATH = "D:\code\wenyi\build\shared;" + $env:PATH

gofmt -l .
go vet ./...
go test -count=1 ./...
```

Focused visual/pixel tests and the gallery live under `examples/fluent-gallery`;
run them for layout, rendering, overlay, focus or input changes. Keep color
tolerances, geometry assertions and deterministic headless captures intact.
If a toolchain, native library or host feature is unavailable, say what was not
run and why; do not claim an unrun check.

## Pull requests

- Keep commits focused and use an imperative subject of at most 72 characters.
- Explain why the change is needed, what changed, risk and verification.
- Add or update tests for behavior, geometry, appearance, overlay or public API
  changes, including light/dark palette and fractional display-scale coverage
  where relevant.
- Update `README.md`, `docs/fluent-design.md`, `CHANGELOG.md` and
  license/NOTICE records when public behavior or dependencies change.
- Include a Developer Certificate of Origin sign-off:

  ```text
  Signed-off-by: Your Name <you@example.com>
  ```

The submitting account supplies the sign-off and is responsible for the change.

Use the pull request template in `.github/PULL_REQUEST_TEMPLATE.md`. Include
the evidence bundle required by [AI_POLICY.md](AI_POLICY.md) for AI-authored or
AI-assisted changes; author-run tests do not replace independent review or
real-device evidence where required.

## Coding notes

- Follow standard Go formatting (`gofmt`) and keep `go vet ./...` clean.
- Resolve every geometry, spacing, radius and state color from explicit
  `Design`/`Metrics`/recipe values; avoid per-component magic numbers.
- Preserve palette/token drift tests against `pkg/fluent/testdata/` and `docs/fluent-design.md`.
- Keep Canvas overlays paint-only and mask native indicators with the declared
  surface bleed; never use private renderer access.
- Do not hide errors or panic across native callback boundaries.
- Do not turn gallery pages into product UI or add demo-local optimization;
  they are visual and runtime capability probes over public APIs.

## License

Contributions are licensed under the Apache License 2.0. See
[LICENSE](LICENSE) and [NOTICE](NOTICE). Fluent 2 token and WinUI 3 resource
reference values are derived from Microsoft open-source projects under the MIT
license; see `pkg/fluent/testdata/README.md`.
