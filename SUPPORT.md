# Support

Release line: **0.1.0**.

## Documentation

- [README](README.md) - project overview, design sources, API and verification
  notes.
- [Fluent 2 design notes](docs/fluent-design.md) - tokens, geometry, fidelity
  gaps and verification details.
- [Gallery guide](docs/gallery.md) - gallery information architecture and
  verification.
- [Contributing guide](CONTRIBUTING.md) - development, testing and pull request
  guidance.
- [Governance](GOVERNANCE.md) - roles and decision process.
- [AI contribution policy](AI_POLICY.md) - AI authorship and merge gates.
- [Maintainers](MAINTAINERS.md) - current maintainers and areas.
- [Releases](RELEASES.md) - versioning and compatibility policy.
- [Security](SECURITY.md) - private vulnerability reporting.
- [Code of conduct](CODE_OF_CONDUCT.md) - community behavior and enforcement.
- [Changelog](CHANGELOG.md) - user-visible changes.

## Bugs and feature requests

Use the GitHub issue templates in `.github/ISSUE_TEMPLATE/`. Include:

- go-wenyi-fluent commit/module version, go-wenyi version and compatible wenyi
  native library version/ABI;
- Go version, OS and architecture;
- wenyi native library path, renderer/backend, driver/GPU and display scale;
- exact commands to reproduce;
- minimal Go code or component scene;
- expected and actual behavior;
- tree/event/capture/status artifacts when available.

Security issues must follow [SECURITY.md](SECURITY.md), not a public issue.
Conduct issues must follow [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md), not a public
issue.

## Platform scope

The primary desktop target is Windows amd64 with `CGO_ENABLED=0`, `go-wenyi`
and the public wenyi shared library (`libwenyi.dll` plus sibling runtime DLLs).
Other platform profiles are not claimed until the wenyi core, `go-wenyi` and
this repository record their own evidence.

This is an independent external project; it is not part of the wenyi repository
or an official Microsoft package.
