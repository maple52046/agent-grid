# Go Style Standard

Go is the primary implementation language of this project. This
standard distills the Google Go Style Guide (its Guide, Decisions, and Best
Practices documents), keeping the rules that drive day-to-day judgment. It is
self-contained for open-source use.

> Source: <https://google.github.io/styleguide/go/>. Formatting is enforced by
> `gofmt` and `goimports`; lints by `go vet` and `golangci-lint`. This document
> covers the judgment calls those tools cannot make.

## Baseline

- The `go` directive in `go.mod` is the language baseline: use only features
  that release provides, and raise it in a change of its own.
  [Effective Go](https://go.dev/doc/effective_go) is assumed knowledge.
- When rules pull in different directions, rank in this order: clarity,
  simplicity, concision, maintainability, consistency. Code is read far more
  often than it is written; optimize for the reader.
- **Format with `gofmt` and `goimports`**; never hand-format around it.
  Generated code is formatted too.
- **Lint with `go vet` and `golangci-lint`**; treat warnings as errors in CI.
- Run `gofmt -l .` (must print nothing), `go vet ./...`, `golangci-lint run`, and `go test ./...` before committing.

## Modules & imports

- Group imports in this order, separated by blank lines: standard library;
  other modules and this module's packages; protocol buffer packages;
  side-effect imports (`import _`). `goimports` sorts within each group.
- Do not rename imports, except to resolve a collision (rename the most local
  or project-specific one) or for generated protobuf packages (`foopb`, no
  underscores). A renamed import follows package naming rules; add a `pkg`
  suffix when the natural name collides with a variable you want (`urlpkg`).
- `import _` only in `package main` or in tests (exception: `embed`). Never
  `import .`.
- Size packages by cohesion: types that interact closely or share unexported
  details belong together, and if a caller must import two packages to use
  either one meaningfully, merge them. Avoid both one package for everything
  and many tiny packages. There is no one-type-per-file rule, but avoid
  multi-thousand-line files.
- Code that is not deliberately a public API lives under `internal/`, so the
  toolchain rejects imports from outside the module.

## Types & data modelling

- Build values with composite literals, not field-by-field assignment. Field
  names are required for types from other packages and recommended for local
  structs with many fields; omit zero-value fields unless the zero value is the
  point.
- Prefer `nil` slices (`var s []T`) to empty literals, test emptiness with
  `len(s) == 0`, and never design an API whose callers must tell `nil` from
  empty.
- Use `:=` for non-zero initialization and `var x T` for a zero value filled
  later (including unmarshal targets). `make` a map before writing to it.
  Preallocate (`make([]T, 0, n)`) only when the size is known and the path is
  performance-sensitive.
- Choose the receiver kind from the method set, correctness before speed: a
  pointer when a method mutates, the type holds uncopyable fields
  (`sync.Mutex`), or it is large; a value for small immutable types, maps,
  funcs, and channels. When in doubt use a pointer, and keep every method of a
  type on the same receiver kind.
- Do not pass pointers to save bytes (`*string` and `*io.Reader` buy nothing);
  large structs are the exception. Never copy a value whose methods are on `*T`
  (`bytes.Buffer`, anything holding a `sync.Mutex`).
- Use `any`, not `interface{}`. Type aliases (`type A = B`) exist only to move
  a type between packages.
- Use generics only for a real requirement across several types: write the
  single-type version first, and never use generics to build DSLs or assertion
  helpers.

## Error handling

- Signal failure with `error` as the last result; on a non-nil error, callers
  treat the other results as unspecified. Exported functions return the `error`
  interface, never a concrete error type (a typed `nil` pointer becomes a
  non-nil `error`).
- No in-band errors (`-1`, `""`, or `nil` meaning "failed"): return
  `(value, ok bool)` or `(value, error)`.
- Handle every error deliberately: handle it, return it, or, rarely, stop the
  program. Discarding one with `_` needs a comment that says why it cannot
  fail.
- Handle the error first and keep the normal path unindented; no `else` after
  an `if` that returns.
- Error strings are lowercase (unless they start with an exported name or a
  proper noun) and have no trailing punctuation, because they are embedded in
  other messages.
- Add context the caller does not already have. Do not repeat what the
  underlying error states (`os` errors already name the path), and do not wrap
  only to say "failed".
- Wrap with `%w` when the cause is part of your documented contract and callers
  may inspect it with `errors.Is` / `errors.As`; use `%v` at system boundaries
  (RPC, storage, process) where the cause must not leak. Put `%w` at the end
  (`"load config: %w"`), except a sentinel used as a category, which leads
  (`"%w: invalid header"`).
- When callers must tell failures apart, give errors structure: sentinel values
  (`var ErrNotFound = errors.New("not found")`) or an error type. Callers use
  `errors.Is` / `errors.As`, never the message text.
- Log or return, not both: a function that returns an error leaves logging to
  its caller.
- No `panic` for expected failures. Panics signal API misuse or a broken
  invariant, and never cross a package boundary as control flow. `MustXxx`
  helpers are for program start-up and package-level initialization only.
- Initialization errors (bad flags or configuration) propagate to `main`, which
  exits with an actionable message; only `main` ends the process.

## Naming

- `MixedCaps` / `mixedCaps` for every multi-word name, constants included
  (`MaxPacketSize`, not `MAX_PACKET_SIZE` or `kMaxPacketSize`). Underscores
  appear only in `Test` / `Benchmark` / `Example` function names, generated
  code, and low-level OS or cgo interop; file names may use them.
- Package names are short, lowercase, unbroken words (`tabwriter`) that say
  what the package provides. Never `util`, `common`, `helper`, or `model`;
  avoid names that collide with common local variables (`count`).
- Do not repeat context the reader already has: the package in its symbols
  (`widget.New`, not `widget.NewWidget`), the receiver in its methods
  (`(p *Project) Name()`, not `ProjectName()`), the type in variable names
  (`users`, not `userSlice`).
- Initialisms keep one case: `URL` / `url`, `ID` / `id`, `userID`, `xmlAPI`;
  never `Url` or `Id`.
- Receivers are one or two letters abbreviating the type, identical across all
  of its methods; never `this` or `self`.
- No `Get` prefix on accessors (`Counts()`, not `GetCounts()`); use `Fetch`,
  `Load`, or `Compute` when the call is expensive, blocks, or can fail.
  Functions that return something get noun-like names (`JobName`); functions
  that do something get verb-like names (`WriteDetail`).
- Name length grows with scope: `i`, `r`, `w`, `ctx` across a few lines,
  descriptive names across long ones. Name constants by role, not value.
- Do not name a variable after a package you import (`url := ...` hides
  `net/url`), and watch for `:=` in an inner scope shadowing an outer variable
  (the classic `ctx, cancel :=` inside an `if`).
- Test-double packages append `test` to the production package
  (`creditcardtest`) and keep names short (`creditcardtest.Stub`).

## Documentation

- Every exported identifier has a doc comment, and so does every unexported
  declaration whose behaviour is not obvious. It is a full sentence that starts
  with the name (`// Encode writes the JSON encoding of req to w.`).
- Every package has exactly one package comment, directly above `package`
  (`// Package agent ...`); a long one goes in `doc.go`.
- Document what a caller could get wrong, not the obvious: non-obvious
  parameters, cleanup obligations ("call Close to release ..."), returned
  sentinels and error types (and whether they are pointers), concurrency safety
  when read-versus-write semantics do not imply it, and context behaviour that
  differs from "cancellation returns `ctx.Err()`".
- Runnable `Example` functions live in `_test.go` files; they are documentation
  that the tests keep correct.
- Name results only when two results share a type or the caller must act on
  one (`(ctx context.Context, cancel func())`); naked returns only in short
  functions.
- Wrap long comment lines for readability (80 to 100 columns is common); keep
  URLs unbroken.

## Comments

Comments explain **intent**, not mechanics. Never narrate what the code does.
The full content rule is binding: see
[`comment-content-rule.md`](comment-content-rule.md).

`TODO` format: `// TODO: <issue link> - <what remains to be done>`

## Functions, state & structure

- Least mechanism: reach for a core language construct, then the standard
  library, then an established dependency, before writing a new abstraction or
  adding a module.
- No fixed line length. Refactor a line that feels too long instead of
  wrapping it: keep function signatures on one line, do not break `if`, `for`,
  or `switch` conditions (extract named locals), and do not split long strings
  or URLs.
- When a signature grows too long, split the function or pass an option struct
  as the last argument (never holding a `context.Context`). Use variadic
  functional options only when most callers need none and options are
  numerous or defined by other packages; options take arguments
  (`FailFast(true)`, not `EnableFailFast()`).
- Prefer synchronous functions that return their results; callers can add
  concurrency, but removing it is hard.
- Libraries hold no mutable package-level state: no global registries,
  service locators, or singletons that tests must reset. Create instances with
  constructors and pass them in; only `package main` wires them together.
- Create an interface only for a real need: several implementations,
  decoupling packages (an architecture port), or narrowing a large type to the
  one or two methods a function uses. The consuming package defines it with
  only the methods it calls; keep it small and document its contract. Accept
  interfaces, return concrete types. Never add an interface or exported hook
  only so tests can swap a dependency.
- Define flags only in `package main`: `snake_case` flag names, `camelCase`
  variables. Configure libraries through Go APIs, and keep CLI code apart from
  library code so the CLI is just one more client.
- `switch` cases do not fall through, so do not end them with `break`; leave an
  enclosing `for` from inside a `switch` with a labeled `break`.
- Build strings with `+` for a few parts, `fmt.Sprintf` for formatting,
  `strings.Builder` in loops, and `fmt.Fprintf` when the target is an
  `io.Writer`. Quote values in human-facing messages with `%q`.
- Use `crypto/rand` for keys, tokens, and anything secret; `math/rand` is
  predictable.

## Concurrency

- Every goroutine has an obvious owner and exit: tie its lifetime to a
  `context.Context` and wait for it (`sync.WaitGroup`, or `errgroup` when only
  the first error matters). A goroutine blocked on a channel that nothing will
  service is a leak, and sending on a closed channel panics.
- `context.Context` is the first parameter, named `ctx`, of every function that
  does I/O or blocks, and is passed explicitly down the call chain. Never store
  it in a struct, never define a custom context type, and create one with
  `context.Background()` only in entrypoints (tests use `t.Context()`).
- Specify channel direction in signatures (`<-chan T`, `chan<- T`) so the
  compiler rejects misuse.
- Hold a lock as a value field (`mu sync.Mutex`) next to the data it guards;
  the containing type is then used by pointer and never copied.
- Document whether a type is safe for concurrent use whenever its
  read-versus-write semantics do not make that obvious.

## Testing

- Use the standard `testing` package only: no assertion libraries and no
  third-party test frameworks. Compare scalars with `==` and structures with
  `cmp.Equal` / `cmp.Diff` (`github.com/google/go-cmp/cmp`), which is for tests
  only.
- A failure must be diagnosable without reading the test: name the function and
  input, report got before want (`Parse(%q) = %v, want %v`), and label diff
  direction (`(-want +got)`).
- Prefer `t.Error` and keep going so one run shows every failure. Use
  `t.Fatal` when continuing is meaningless: failed setup, or one table row
  inside its own `t.Run`. Never call `t.Fatal` from a goroutine other than the
  test's own.
- Write table-driven tests when cases share logic: name the fields in each row
  and identify rows by a name or their input, never by index. Cases that need
  different logic get separate test functions, not a branch in the loop body.
- Subtest names are short identifiers, without spaces or slashes, usable with
  `go test -run`.
- Test helpers do setup and cleanup: call `t.Helper()`, fail with `t.Fatalf`
  inside the helper, and register teardown with `t.Cleanup`. Shared validation
  logic returns a value or an `error` instead of taking `*testing.T`.
- Check errors by meaning (`errors.Is`, `errors.As`), never by comparing
  message strings; when a table only cares whether an error occurred, use a
  `wantErr bool`.
- Test files sit beside the code (`foo_test.go`): `package foo` for white-box
  tests, `package foo_test` for black-box tests or to break an import cycle.
- Test integrations over their real transport against a fake backend (for
  example `net/http/httptest`) instead of hand-writing a fake client.
- Scope setup to the tests that need it; use `TestMain` only when every test
  shares expensive setup that needs teardown.

```go
func TestParse(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Duration
	}{
		{name: "seconds", input: "3s", want: 3 * Second},
		{name: "empty", input: "", want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.input)
			if err != nil {
				t.Fatalf("Parse(%q) returned error: %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("Parse(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
```

## Parting rule

**Be consistent** with surrounding code; let consistency converge toward this
standard over time rather than freezing an older local style.
