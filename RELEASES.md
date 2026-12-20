# Release policy

Current version: **0.1.0**. This is the initial release line.

## Versioning

go-wenyi-fluent uses Semantic Versioning for the Go module:

```text
MAJOR.MINOR.PATCH
```

- `MAJOR` changes for incompatible public Go API changes after 1.0.
- `MINOR` changes for backward-compatible functionality or new components.
- `PATCH` changes for backward-compatible fixes.

The Go module version is expressed by Git tags `vMAJOR.MINOR.PATCH`. The kit
depends on a compatible `github.com/dingtongbin/go-wenyi` module and a
compatible wenyi native library ABI (currently **0.1.0**). A release must state
the minimum compatible `go-wenyi` version and wenyi ABI line; native, binding
and kit versions are not silently interchanged.

## Branches and tags

- `main` is the development branch and is expected to build and pass tests.
- Release candidates are tagged `vMAJOR.MINOR.PATCH-rc.N`.
- Final releases are tagged `vMAJOR.MINOR.PATCH`.
- Tags are immutable. A bad release is superseded by a new patch release, never
  by moving an existing tag.

A release tag must agree with the changelog, module metadata, license/NOTICE
records, Fluent 2 / WinUI 3 reference fixtures and the compatible `go-wenyi`
version.

## Release criteria

A release is published only when:

1. the applicable test commands pass on supported platforms (`go test -count=1
   ./...`, `go vet ./...`, `gofmt -l .` empty);
2. deterministic light/dark and fractional display-scale visual/pixel checks
   and gallery tests pass;
3. `README.md`, `docs/fluent-design.md`, `CHANGELOG.md`, `NOTICE` and `LICENSE`
   agree with the release;
4. real-window or real-device checks required for the supported platform are
   recorded;
5. no Microsoft font binaries or unlicensed assets are included.

Skipped tests are not treated as passes. Unsupported platforms are listed as
unsupported and are not implied by a Windows pass.

## Compatibility

The public Go package `github.com/dingtongbin/go-wenyi-fluent/pkg/fluent`
(package `fluent`) follows Semantic Versioning once a release line is
established. It
is an independent external component kit built only on the public `go-wenyi`
API; private headers, internal packages, resolution fixtures and raw C ABI
declarations are not public contracts. Pre-1.0 releases may still make
incompatible changes with a clear changelog entry, but published compatibility
rules should be followed where possible.

## Deprecation

When a public Go API is deprecated, documentation identifies the replacement
and the planned removal version. Pre-1.0 deprecations may be removed in a later
minor release with a changelog entry.

## Security releases

Critical security fixes may be released outside the normal feature cadence. See
[SECURITY.md](SECURITY.md).

## Support

There is no guaranteed support window for pre-1.0 releases beyond the latest
patch of the current release line. Supported platforms and known limitations
are documented in [README.md](README.md) and [SUPPORT.md](SUPPORT.md).
