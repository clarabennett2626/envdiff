# envdiff 🔀

Compare two `.env` files and show the differences.

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/clarabennettdev/envdiff)](https://goreportcard.com/report/github.com/clarabennettdev/envdiff)

Spot missing keys, changed values, and extra variables between environments at a glance.

## Install

```bash
go install github.com/clarabennettdev/envdiff@latest
```

## Usage

```bash
envdiff .env.dev .env.prod
```

## Output

```diff
+ SENTRY_DSN         (only in .env.prod)
- DEBUG_MODE          (only in .env.dev)
~ DATABASE_URL        (values differ)
~ REDIS_HOST          (values differ)
```

| Symbol | Meaning |
|--------|---------|
| `+` | Key only in second file |
| `-` | Key only in first file |
| `~` | Key in both, values differ |

## Use Cases

- Verify staging matches production before deploy
- Audit `.env.example` against real configs
- Catch missing environment variables in CI

## License

MIT
