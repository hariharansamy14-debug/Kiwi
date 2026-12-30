# Security Policy

## Project Status

Kiwi Kernel is an **experimental** operating-system kernel. It is **not**
production-ready and must **not** be used to run untrusted code or protect
sensitive workloads.

See [docs/SECURITY.md](docs/SECURITY.md) for the current threat model,
implemented mitigations, and known unmitigated vulnerabilities.

## Supported Versions

Only the latest commit on the default branch is actively maintained during
experimental development.

## Reporting a Vulnerability

Please report security issues privately using the repository's GitHub
Security Advisories tab (once hosted on GitHub) rather than opening a public
issue for exploitable vulnerabilities. Include:

- Affected commit hash and subsystem.
- Reproduction steps (preferably a minimal QEMU command or host unit test).
- Expected versus observed behavior.
