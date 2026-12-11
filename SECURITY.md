# Security Policy

## Reporting a vulnerability

Please **do not** report security vulnerabilities through public issues.

Report them privately through the **Security → Report a vulnerability** tab of this repository (`https://github.com/Solusi-Koding/sorak/security/advisories/new`). Include:

- the type of issue and its impact,
- steps to reproduce,
- the affected version or commit.

Reports are answered as soon as possible. Once a fix is released, the reporter is credited in the release notes if they wish.

Areas of particular interest: authentication & session handling, role-based access control (`owner`, `admin_event`, `petugas_gate`, `kasir`), waiting-room admission tokens, ticket reservation/anti-double-scan/payment boundaries, PDF export inputs, and SQL query safety.

## Supported versions

Security fixes are released only for the latest version on the `main` branch.
