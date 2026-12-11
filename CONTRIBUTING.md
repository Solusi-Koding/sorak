# Contributing

Thanks for your interest in **SorakLive**!

## Workflow

1. Open an issue before large changes so we agree on the direction before coding.
2. Fork the repo and branch off `main`.
3. Follow the [Local development](./README.md#local-development) setup in the README.
4. Make sure every check passes before opening a pull request:

   ```sh
   make test && make build
   ```

5. Never edit database migrations that have already been released; add a new migration under `backend/database/migrations/` and register it in `migrations.go`.

## Code guidelines

- Keep `backend/` (Laravel Go) and `frontend/` (Svelte 5) cleanly separated while preserving the single-binary `//go:embed` production build.
- Public UI copy is in Indonesian, written clearly for event attendees without technical jargon.
- Keep seat locks, waiting-room capacity accounting, gate scan state, and finance calculations atomic (`db.Transaction`) and validate inputs via `go.laravel.com/validation`.
- Never commit `.env`, SQLite database files, or local build artifacts (`dist/`).

## License of contributions

SorakLive is licensed under **AGPL-3.0-or-later**. By submitting a pull request you agree that your contribution is released under the same license.

## Reporting bugs

Use the **Bug report** template when opening an issue. For security issues, follow [SECURITY.md](./SECURITY.md).
