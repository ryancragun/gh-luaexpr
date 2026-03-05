# gh-luaexpr

A GitHub CLI extension that translates Lua-style `if/then/elseif/else/end`
expressions into GitHub Actions expression syntax.

This was written because too many damn times I've written increasingly complex
nested ternary expressions and wanted to lose my mind. Instead it can now take
in the same expression written in lua syntax and return it in actions expression
syntax.

## Installation

```bash
gh extension install ryancragun/gh-luaexpr
```

Or install locally for development:

```bash
gh extension install .
```

## Usage

```bash
gh luaexpr <expression>
```

### Examples

#### Simple if/then/else

```bash
gh luaexpr "needs.job.result == 'success' then 'deploy' else 'skip' end"
```

**Output:**
```
(needs.job.result == 'success') && 'deploy' || 'skip'
```

#### Multiple elseif branches

```bash
gh luaexpr "if github.ref == 'refs/heads/main' then 'prod' elseif github.ref == 'refs/heads/staging' then 'staging' else 'dev' end"
```

**Output:**
```
(github.ref == 'refs/heads/main') && 'prod' || (github.ref == 'refs/heads/staging') && 'staging' || 'dev'
```

#### With logical operators

```bash
gh luaexpr "needs.job1.result == 'success' and needs.job2.result == 'success' then 'proceed' else 'skip' end"
```

**Output:**
```
(needs.job1.result == 'success' && needs.job2.result == 'success') && 'proceed' || 'skip'
```

#### Nested expressions

```bash
gh luaexpr "if github.ref == 'refs/heads/main' then if needs.test.result == 'success' then 'prod' else 'staging' end else 'dev' end"
```

**Output:**
```
(github.ref == 'refs/heads/main') && ((needs.test.result == 'success') && 'prod' || 'staging') || 'dev'
```

## Operator Translation

| Lua          | GitHub Actions |
|--------------|----------------|
| `and`        | `&&`           |
| `or`         | `||`           |
| `not`        | `!`            |
| `==`         | `==`           |
| `!=` or `~=` | `!=`           |
| `<`, `>`, `<=`, `>=` | (same) |

## Use Cases

This extension is particularly useful when working with GitHub Actions workflows that require complex conditional logic. Instead of manually constructing nested ternary-like expressions with `&&` and `||`, you can write more readable Lua-style conditionals.

### Example: Deployment Environment Selection

**Lua expression:**
```lua
if github.ref == 'refs/heads/main' then 'production'
elseif github.ref == 'refs/heads/staging' then 'staging'
elseif startsWith(github.ref, 'refs/heads/feature/') then 'development'
else 'preview'
end
```

**GitHub Actions output:**
```yaml
environment: ${{ (github.ref == 'refs/heads/main') && 'production' || (github.ref == 'refs/heads/staging') && 'staging' || (startsWith(github.ref, 'refs/heads/feature/')) && 'development' || 'preview' }}
```

### Example: Conditional Job Execution

**Lua-ish expression:**
```lua
needs.build.result == 'success' and needs.test.result == 'success' then 'true' else 'false' end
```

**GitHub Actions output:**
```yaml
if: ${{ (needs.build.result == 'success' && needs.test.result == 'success') && 'true' || 'false' }}
```

## Development

### Building

```bash
go build -o gh-luaexpr
```

### Testing

Run the test suite:

```bash
./test_cases.sh
```

## License

MIT

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Related

- [GitHub CLI Extensions](https://docs.github.com/en/github-cli/github-cli/creating-github-cli-extensions)
- [GitHub Actions Expressions](https://docs.github.com/en/actions/learn-github-actions/expressions)
