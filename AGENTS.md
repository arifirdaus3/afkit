# AGENTS.md

Rules for humans and agents working in this Go module (`github.com/arifirdaus3/afkit`).

## Sources of truth

Follow these in order when they conflict with habit or inventiveness:

1. This file
2. [Effective Go](https://go.dev/doc/effective_go)
3. Google Go style: [Guide](https://google.github.io/styleguide/go/guide), [Decisions](https://google.github.io/styleguide/go/decisions), [Best practices](https://google.github.io/styleguide/go/best-practices)
4. `gofmt` / `goimports`, then `.golangci.yaml`

## Goals

You ship modular packages, clean architecture, readable idiomatic Go, Google style, zero comments, and tests that cover edges.

## Modularity

Treat each top-level package as a module you can add or remove without rewriting the rest of the tree.

- One directory under the module root = one product capability (`aflog`, later `afhttp`, `afconfig`, and so on).
- A module owns its types, constructors, tests, and optional `README.md`. Callers import it; nothing reaches into another module's unexported internals.
- Modules stay independently buildable and testable: `go test ./aflog` must pass with no sibling modules present.
- Cross-module imports go one way and stay rare. Prefer the stdlib and small shared contracts over a web of kit-internal imports.
- Do not create a catch-all glue package. Wiring lives in the consumer app (`cmd/...` or the caller's main module), not inside afkit.
- Adding a module means a new package directory plus tests. Removing a module means delete that directory and drop its imports at call sites. No shared god-object to untangle.
- Optional features use separate packages or build tags, not `if featureX` flags buried inside an unrelated package.
- Public API of a module stays small and stable. Hide the rest.

## Architecture

Keep dependency arrows pointing inward.

| Layer | Holds | May import |
|-------|--------|------------|
| Domain / core | Types, rules, pure logic | Stdlib only (or other core packages) |
| Application / use cases | Orchestration | Domain + ports (interfaces) |
| Adapters | HTTP, DB, filesystem, third-party SDKs | Application + domain |
| `cmd` / wiring | Construction, config, process entry | Everything |

Rules:

- Put interfaces next to the code that consumes them. Return concrete types; accept interfaces.
- One package, one job. Name the package after what it provides (`aflog`, not `utils` or `helpers`).
- No package named `common`, `util`, `misc`, or `shared`.
- Push I/O and time to the edges. Pass `context.Context`, clocks, and stores as dependencies.
- Prefer constructor injection (`New(...)`) over package-level mutable state.
- Keep cycles out of the import graph. Split packages when a cycle appears.
- Prefer many small packages over one large "kitchen sink" package.

## Readability

A stranger should follow a file top to bottom on the first pass.

- Choose the boring solution that reads like prose. Clever code loses.
- Name things so the call site explains itself: `aflog.Info(ctx, "checkout failed", kv...)` needs no footnote.
- Keep control flow linear. Read down; jump less. Early return over nested `if`/`else`.
- Put the happy path first. Handle errors and edges after, close to where they appear.
- Prefer small functions and short files. Split when a reader loses the thread.
- Align structure with how someone thinks about the problem: setup, work, result.
- Avoid deep type hierarchies, reflection, and hidden side effects in getters or package `init` when a plain function works.
- Match local patterns so neighboring files feel like one author.
- If two designs work, pick the one that needs less explanation.

## Effective Go

Apply [Effective Go](https://go.dev/doc/effective_go) as day-to-day craft:

- Format with `gofmt`. Do not hand-format.
- Name packages short, lower-case, single-purpose. Exported names read clearly with the package prefix (`aflog.Info`, not `aflog.AflogInfo`).
- Constructors: `New` when the package owns one primary type; `NewType` when several types need constructors.
- Single-method interfaces take an `-er` name (`Reader`, `Closer`) when that fits. Reuse canonical method names (`Read`, `Write`, `Close`, `String`) only with the same meaning and signature.
- Return `error` as the last result. Wrap with context (`fmt.Errorf("op: %w", err)`). Sentinel errors use `Err` prefix; error types use `Error` suffix.
- Make the zero value useful when you can.
- Prefer slices, maps, and channels that match the problem. Avoid premature abstraction.
- Goroutines need clear ownership and shutdown. Pass `context.Context`. Do not leak goroutines.
- Prefer early returns over deep nesting.

## Google Go style

Style priority from the [Guide](https://google.github.io/styleguide/go/guide): **clarity, simplicity, concision, maintainability, consistency**.

- Clarity ranks first. Readable code beats short or fancy code.
- Keep abstractions shallow. Add layers when a real dependency boundary exists.
- Names: full words for exported identifiers; short names for short scopes (`i`, `ctx`, `err`, `r` for a reader in a few lines).
- Group related declarations. Keep functions short enough to read without scrolling a novel.
- Errors carry enough context for the caller to act. Failure messages name the operation.
- Match existing patterns in this repo before inventing new ones.
- Follow [Decisions](https://google.github.io/styleguide/go/decisions) and [Best practices](https://google.github.io/styleguide/go/best-practices) for naming, error handling, concurrency, and package layout when this file stays silent.

## No comments

Write no comments in Go source.

- No line comments, block comments, or "what this does" narration.
- No TODO/FIXME comments. Track work in issues.
- Names, types, function signatures, and tests carry intent.
- Keep compiler and tool directives only: `//go:generate`, `//go:embed`, `//go:build`, and matching build tags.

If a block needs a comment to make sense, rename, extract a function, or simplify the design.

## Clean code

- Each function does one thing at one level of abstraction.
- Prefer pure functions for domain logic. Side effects stay at the edges.
- Delete dead code. Do not leave commented-out blocks.
- Avoid magic numbers and stringly APIs. Use typed constants or small types.
- Check every `error`. Do not assign to `_` unless the ignore is intentional and the reason is obvious from the call site name or test.
- Limit global state. If a package uses a global (for example a logger), expose a way to replace or reset it in tests.
- Run `golangci-lint` clean for touched packages.

## Testing

Everything you add stays testable. Cover happy paths and edges.

- Prefer table-driven tests ([Google decisions](https://google.github.io/styleguide/go/decisions)).
- Name tests `TestType_Method_scenario` or `TestFunc_scenario`.
- Cover edges: empty input, nil, zero values, boundaries, timeouts, canceled contexts, duplicate calls, error returns from dependencies.
- Inject fakes or interfaces for I/O. Use `t.Helper()` in helpers. Prefer `t.Run` for subcases.
- Race-sensitive code: run with `-race` in mind; avoid data races in package globals.
- Assert behavior, not implementation details.
- Keep tests in the same package (`package foo`) when you need white-box access; use `package foo_test` for public API contracts.
- A change without tests that prove the behavior (including failure modes) is incomplete.

## Workflow for agents

1. Read neighboring packages before you invent structure.
2. Decide which module owns the change. Add a new top-level package when the capability stands alone.
3. Sketch the dependency direction; keep domain free of adapters; keep modules removable.
4. Implement the smallest API that solves the request and reads clean at the call site.
5. Add table-driven tests with edge cases. Prove the module in isolation.
6. Run `go test` on that package (and `./...` when imports span modules) plus `golangci-lint run` on touched paths.
7. Leave the tree greener than you found it in the files you touched.

## Out of scope for style debates

Do not introduce frameworks for "clean architecture" theater. No unnecessary interface files, no repository boilerplate for in-memory maps, no comment banners between sections. Architecture shows up in package boundaries, import direction, and whether you can delete a module in one step.
