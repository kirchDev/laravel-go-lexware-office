# laravel-go-lexware-office

Lexware Office API client for Laravel for Go. Module `github.com/kirchDev/laravel-go-lexware-office`, package `lexwareoffice`.

## Commands

- Run `pnpm install` once. The gate is `pnpm check && test -z "$(gofmt -s -l .)" && go vet ./... && golangci-lint run && go test ./...`. Run `pnpm check:fix` and `gofmt -s -w .` to format.
- Target `dev` in PRs. Use Conventional Commits and keep the Husky hooks enabled. bumpthis tags releases from `main`.

## Architecture

- `New` installs the package, `Register` reads environment settings and adds the optional routes, and `From(ctx)` retrieves the registered client.
- Resource methods share `transport.go` for HTTP and retries. `pacing.go` counts HTTP attempts per API key and wall-clock second in the framework cache. `codec.go` decodes DTOs and projects their writable fields.
- Tests boot an application with `laraveltest.New` and fake outgoing requests with `httpclienttest.New`. The [PHP reference contract](https://github.com/kirchDev/laravel-lexware-office/blob/main/CONVENTIONS.md) defines the shared wire behavior.

## Things that are easy to get wrong

- Preserve decimal lexemes, RFC 3339 strings, empty arrays and empty role objects. Keep the fixtures and bundled PEM byte-identical to the PHP reference.
- A voucher update without the `Files` list would delete its receipts, so the client rejects it. Contact and voucher number searches need HTML-encoded `&`, `<` and `>`, article filters do not.
- Contact and article updates need the revision from the latest read. Writes return action results. Replacing a subscription deletes the old ID before creation.
- Pace every attempt, including uploads and retries. The shared counter needs atomic add and increment on one consistent store. Applications verify consistency and expiry cleanup for failover, storage-backed, DynamoDB, and other custom stores. Mixed-language Redis workers need the same physical key prefix and compatible plain-integer codecs.
- Adjacent windows can admit up to twice the configured rate across their boundary. Pacing waits use the attempt timeout and honor context cancellation. Configure the cache backend's I/O timeout as well. Retry writes after a 5xx only when configured.
- The framework treats environment literals `null`, `(null)`, `empty`, and `(empty)` as unset.
- Verify webhooks before decoding. Strip JSON whitespace outside strings and retain field order and escapes. Dispatch the generic event before any typed event.
- Keep CI workflows as pinned reusable calls and keep the Claude and Codex denial rules in parity.
