# Contributing to laravel-go-lexware-office

This project follows the [Contributor Covenant Code of Conduct](CODE_OF_CONDUCT.md). By participating, you agree to uphold it.

## Reporting issues

- **Questions, ideas, possible bugs**: the [Discord forum](https://discord.kirch.dev/).
- **Confirmed bugs**: a [Bug report](https://github.com/kirchDev/laravel-go-lexware-office/issues/new?template=bug_report.yml), with a minimal reproduction.
- **Features**: a [Feature request](https://github.com/kirchDev/laravel-go-lexware-office/issues/new?template=feature_request.yml).
- **Security vulnerabilities**: **never** a public issue — follow [SECURITY.md](SECURITY.md).

## Development setup

Requires Go **1.27+**, golangci-lint **2.15**, Node **24+**, and pnpm **12**. After cloning, run `pnpm install` to set up the Husky hooks.

```bash
pnpm check && test -z "$(gofmt -s -l .)" && go vet ./... && golangci-lint run && go test ./...
```

Run `pnpm check:fix` and `gofmt -s -w .` to fix formatting. The Go tests use HTTP fixtures and an application test client.

## Branching & PRs

1. Branch off `dev` and open the PR against `dev`. Never push to `main`.
2. Conventional Commits, enforced by commitlint. Mark a breaking change with `!` or a `BREAKING CHANGE:` footer.
3. One concern per PR.
4. Changing a default? Update the README, this file or the comment beside it.

Husky lints and formats staged files on commit; if a hook fails, fix it and commit again — **no `--no-verify`** unless explicitly asked.

## AI agents

Agent guidance lives in [`AGENTS.md`](AGENTS.md). Claude Code (v2.1.277+) loads it only while no `CLAUDE.md` or `CLAUDE.local.md` sits in or above the working directory — don't add a `CLAUDE.md`.

## License

By contributing, you agree that your contributions will be licensed under the [MIT License](LICENSE).
