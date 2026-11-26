# Architecture Standard

This project follows **The Clean Architecture** (Robert C. Martin). This
document adapts its single load-bearing rule — *The Dependency Rule* — to a
Go codebase. It is self-contained so the project can be used and
open-sourced independently.

> Source of the underlying principles: Robert C. Martin, *The Clean
> Architecture*, 2012. <https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html>

## The Dependency Rule

Source-code dependencies point **inwards only**. An inner layer must never name
anything declared in an outer layer (no function, type, constant, or data
format defined further out). Data crossing a boundary is a plain structure
owned by the inner layer — never a framework-shaped or driver-shaped value.

In Go the rule is about import paths: a package in an inner layer never
imports a package from an outer layer, directly or through a helper package.
The compiler's ban on import cycles does not enforce it, because an inner
package importing an outer one compiles as long as nothing imports it back.
Check the direction in review and, once the layout grows, in CI (for example
with the `depguard` linter of `golangci-lint`).

Wire and storage shapes — `json` / `db` struct tags, generated protobuf types,
`*sql.Rows`, HTTP request structs — stay in adapters, which convert them to
domain structs at the boundary.

## Layers (inner to outer)

1. **Domain (innermost).** The core types of the system and the contracts that
   describe its behaviour. Pure data and abstractions: no I/O, no concurrency
   runtime, no clock, no filesystem, no third-party framework beyond a minimal
   data-modelling/serialization dependency.
2. **Use cases.** Application policy: orchestrate the domain types to fulfil a
   request. Depends only on the domain layer and on the **abstract ports**
   below — never on a concrete adapter.
3. **Interface adapters.** Convert between the domain form and the outside
   world: parsers/serializers, persistence backends, the CLI/HTTP surface.
   They depend inwards on the domain/use-case layers and implement the ports.
4. **Frameworks & drivers (outermost).** Concrete details: the runtime, the
   system clock, the filesystem, databases, network clients, third-party
   libraries. Mostly glue wired together at the composition root.

## Ports (cross dependencies via inversion)

When an inner layer must trigger work that lives further out (persist data, read
a clock, call a service), it depends on an **abstract port** — an abstraction
defined inward — and the outer layer provides the implementation. The use-case
layer references only these abstractions, so adding a new backend, a new
transport, or a new driver never edits the core.

A port is a small Go interface declared in the package that consumes it —
usually a use-case package — listing only the methods that package calls; a
need for a single function can be a function type (a clock as
`func() time.Time`). Domain and use-case code may hold `time.Time` values but
never calls `time.Now`: the clock is a port too.

Go interfaces are satisfied implicitly, so an adapter imports only the domain
types it converts to, not the port it implements. Use-case constructors accept
ports and return concrete types
(`func NewService(store Store, now func() time.Time) *Service`); only the
composition root in `package main` builds concrete adapters and passes them in.
Declare a port only where an inner package needs an outer capability; do not
mirror every adapter with an interface.

## Project rules derived from the above

- The domain MUST NOT depend on adapters, drivers, frameworks, or a concurrency
  runtime.
- A concrete adapter depends on the core's abstractions; the core never names a
  specific adapter. Adapters are selected at the composition root.
- Drivers sit behind ports. Swapping one driver for another is a new
  implementation of an existing abstraction, not a change to the domain or use
  cases.
- Data crossing boundaries is a domain-owned type, never a driver-specific
  structure or a raw record leaking outward.
- Side-effecting details (which database, which transport, which time source)
  are *details* and live at the edges.

## Recommended layout

```
go.mod
cmd/<binary>/main.go    # composition root: reads config, builds adapters, injects them, runs
internal/
  domain/<concept>/     # entities, value objects, domain errors
  app/<capability>/     # use cases and the port interfaces they consume
  adapter/<technology>/ # e.g. adapter/postgres, adapter/httpapi: implement ports, map data
```

Directories name the layer; each package is named for what it provides
(`package agent`, `package postgres`), never `util` or `common`. Everything
lives under `internal/` unless it is deliberately a public library. Unit tests
sit beside the code in `_test.go` files and replace ports with fakes; tests
that need a real driver live beside the adapter they exercise.

## Testability consequence

Because policy does not depend on details, use cases and domain logic are
unit-testable without a runtime, without a real clock, and without touching the
filesystem or network — test doubles implement the ports. This is the property
the architecture exists to guarantee.
