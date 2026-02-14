# envdiff

Compare two .env files and show differences.

## Usage

```
envdiff <file1.env> <file2.env>
```

## Output

- `+` — Key only in second file
- `-` — Key only in first file
- `~` — Key exists in both but values differ

## Example

```bash
$ envdiff .env.dev .env.prod
+ API_KEY                        = xyz789  (only in .env.prod)
~ DB_HOST                        : "localhost" → "production.db.com"
- DEBUG                          = true  (only in .env.dev)

3 difference(s) found.
```

## Install

```
go install github.com/clarabennett2626/envdiff@latest
```
