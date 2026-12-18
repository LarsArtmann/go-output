# Contributing to go-output

Thank you for your interest in contributing to go-output!

## Getting Started

1. Fork the repository
2. Clone your fork: `git clone https://github.com/YOUR_USERNAME/go-output.git`
3. Add the upstream remote: `git remote add upstream https://github.com/larsartmann/go-output.git`
4. Create a feature branch: `git switch -c feature/your-feature-name`

## Development Setup

This project is a Go multi-module workspace: 19 modules (the root library plus 18 sub-modules), each with its own `go.mod`.

### Initial Setup

The workspace file is generated from the committed template and is gitignored:

```bash
nix run .#setup-workspace   # generates go.work from go.work.example
```

Without Nix, copy the template by hand: `cp go.work.example go.work`. Every sub-module pins a released sibling version and carries `replace` directives, so with `go.work` present the local tree always wins.

### Build & Test

Nix is the source of truth. `go build ./...` run from the repository root builds only the root module; the flake apps iterate every module:

```bash
nix develop       # Dev shell (Go 1.27, golangci-lint, gopls)
nix run .#build   # Build all 19 modules
nix run .#test    # Test all 19 modules
nix run .#lint    # golangci-lint across all modules
```

Without Nix, run `go` from inside the module you are changing (with `go.work` present):

```bash
cd table && go test ./...
```

### Tidy Dependencies

After changing imports, tidy every module at once:

```bash
nix run .#tidy   # go mod tidy across all 19 modules
```

## Making Changes

1. Keep changes focused and atomic
2. Follow existing code style (enforced by golangci-lint)
3. Add tests for new functionality
4. Update documentation as needed
5. Keep commits small and descriptive

## Commit Messages

Follow the conventional commit format:

```
type(scope): description

[optional body]

[optional footer]
```

Types: `feat`, `fix`, `docs`, `style`, `refactor`, `test`, `chore`, `perf`, `ci`

Examples:

- `feat(table): add streaming renderer support`
- `fix(d2): correct SQL table constraint rendering`
- `docs(readme): add registry system documentation`

## Testing

All changes must pass tests:

```bash
nix run .#test             # all 19 modules
nix run .#test-race        # race detector on nom + tui (the concurrency-sensitive modules)
nix run .#test-race-all    # race detector on every module (slower)

# Fuzz one target (run inside its module, here markdown/)
go test -fuzz=FuzzMarkdownTable -fuzztime=1m
```

## Code Quality

- All code must pass `nix run .#lint` (golangci-lint across every module)
- Test coverage floor: 80% per module (enforced in CI and by `scripts/pre-tag-check.sh`)
- No production-code duplication at the `art-dupl -t 4` gate ([ADR 005](docs/adr/005-duplication-thresholds.md))
- File size: 800 lines is a warn-only threshold; split a file when it carries two responsibilities, not because of its line count
- Sub-modules must not import `internal/` packages from root (Go forbids it)

## Pull Request Process

1. Update the README.md if you add new features
2. Update CHANGELOG.md with your changes (following [Keep a Changelog](https://keepachangelog.com/) format)
3. Ensure all tests pass and linter is clean
4. Push your branch and create a pull request
5. Respond to review feedback

## Reporting Issues

When reporting issues, include:

- Go version (`go version`)
- Library version (git commit or tag)
- Minimal reproduction case
- Expected vs actual behavior

## Questions?

Feel free to open an issue for questions or discussions.

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
