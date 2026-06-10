# Contributing to netlifeguru/mapper

Hello! 👋 Thanks for your interest in contributing to the `mapper` project.

The project provides lightweight mapping helpers for converting database rows and dynamic values into typed Go values and structs.

These guidelines help keep contributions consistent, predictable, and safe across supported mapping scenarios.

---

## 🐛 Reporting Issues

If you find a bug or have a feature suggestion, use the [GitHub Issues](https://github.com/netlifeguru/mapper/issues) tab.

When reporting an issue, include:

* A clear description of the problem.
* A minimal example that reproduces the issue.
* The source value and its Go type.
* The destination type.
* What you expected to happen.
* What actually happened.
* The full error message, if applicable.
* Your operating system and Go version.

For mapping issues, include the relevant model definition.

```go
type User struct {
	ID        int64     `db:"id"`
	Name      string    `db:"name"`
	CreatedAt time.Time `db:"created_at"`
}
```

If the issue involves database values, also include the driver and the actual type returned by the driver where possible.

Remove credentials, connection strings, and production data before posting an issue.

---

## 📦 Pull Requests

> **Note:** Do not create pull requests directly against the `main` branch.
> Create a feature or fix branch first, such as `fix/null-time-mapping` or `feat/custom-value-conversion`.

Pull requests should:

* Include tests for new functionality and bug fixes where applicable.
* Reference the related issue, if one exists.
* Be clearly named and scoped.
* Keep changes focused.
* Avoid mixing unrelated changes.
* Preserve existing mapping behavior unless a breaking change has been discussed.
* Update documentation when exported behavior changes.

Changes should consider their effect on:

* struct field mapping
* `db` and `json` tags
* pointer values
* nullable values
* primitive type conversion
* slices and maps
* time values
* row scanning
* custom mapping interfaces
* reflection metadata caching

---

## 🌿 Branch Names

Use short, descriptive branch names.

Examples:

```text
feat/custom-scanner
fix/nil-pointer-assignment
fix/uint-overflow
docs/row-mapping
test/nullable-values
refactor/type-metadata
```

Recommended prefixes include:

* `feat/`
* `fix/`
* `docs/`
* `test/`
* `refactor/`
* `chore/`

---

## ✏️ Commit Messages

We use conventional commit messages to keep the project history structured.

Prefix commit messages with one of the following types:

* `feat:` – new functionality
* `fix:` – bug fixes
* `docs:` – documentation changes
* `test:` – new or updated tests
* `refactor:` – code changes that do not add a feature or fix a bug
* `chore:` – maintenance, dependency updates, or cleanup
* `style:` – formatting-only changes
* `perf:` – performance improvements
* `ci:` – CI/CD configuration changes
* `build:` – build system or dependency changes
* `revert:` – reverting a previous commit

Examples:

```text
feat: add custom scan mapper support
```

```text
fix: preserve nil pointer values during assignment
```

```text
test: add nullable time mapping cases
```

Each commit should represent one meaningful change.

When fixing a bug, include the fix and its corresponding test in the same commit where practical.

---

## 🧪 Testing

Run the full test suite before submitting a pull request:

```bash
go test ./...
```

Disable cached test results when verifying mapping behavior:

```bash
go test -count=1 ./...
```

For concurrency-sensitive changes, including metadata cache changes, also run:

```bash
go test -race ./...
```

Run a specific test when working on a focused mapping case:

```bash
go test ./... -run TestAssignValue
```

New features and bug fixes should include tests where applicable.

Tests should cover:

* successful assignments
* invalid assignments
* `nil` source values
* pointer destinations
* numeric overflow
* signed and unsigned conversions
* nullable structs
* `time.Time`
* `[]byte` and string conversions
* slices
* maps
* struct tags
* ignored fields
* missing columns
* custom scan mapping
* row scanning errors
* concurrent metadata access where relevant

---

## 🧭 Mapping Behavior

Mapping behavior should remain explicit and predictable.

Contributions should avoid silent conversions that can hide data errors.

Examples of expected behavior include:

* `nil` may reset pointers, slices, maps, interfaces, and supported nullable values.
* Numeric conversions must reject overflow.
* Negative values must not be assigned to unsigned destinations.
* Struct fields may be resolved from `db` tags, `json` tags, field names, or supported normalized names.
* Fields marked with `db:"-"` or `json:"-"` must be ignored.
* `time.Time` should only accept supported time representations.
* Unsupported assignments should return an error.
* Pointer values should be allocated only when a non-`nil` source value is assigned.

Avoid adding broad implicit conversions unless their behavior is well-defined and covered by tests.

---

## 🧩 Public API Changes

Changes to exported functions, interfaces, types, errors, or behavior should include:

* tests
* Go documentation comments
* updated documentation
* examples where relevant
* migration guidance for breaking changes

Avoid breaking existing public APIs unless the change has been discussed and approved.

Prefer adding a focused helper over changing established mapping behavior unexpectedly.

---

## 🏷️ Struct Tags

The mapper supports field-name resolution through struct tags.

Examples:

```go
type User struct {
	ID    int64  `db:"id"`
	Name  string `db:"name"`
	Email string `json:"email"`
}
```

Contributions involving field resolution should preserve the documented precedence and behavior of:

* `db` tags
* `json` tags
* ignored fields
* exported fields
* normalized field names
* snake-case field names

Changes to tag resolution must include tests for conflicts and edge cases.

---

## 👉 Pointer and Nil Handling

Pointer and `nil` behavior is an important part of the public mapping contract.

Examples:

```go
type User struct {
	Name *string `db:"name"`
}
```

When the source value is `nil`, the destination pointer should remain or become `nil`.

When the source value is non-`nil`, the mapper may allocate the destination pointer and assign the converted value.

Changes in this area should include tests for:

* single pointers
* nested pointers
* nullable structs
* `nil` interfaces
* zero values
* failed pointer assignments

---

## 🔢 Numeric Conversions

Numeric conversions must be safe.

Contributions should ensure that:

* overflow is detected
* negative values are rejected for unsigned destinations
* unsupported numeric source types return an error
* conversions do not silently truncate values in unsafe ways
* platform-dependent `int` and `uint` behavior is tested where relevant

Any new numeric conversion should include boundary tests.

---

## ⏱️ Time Values

Time mapping should remain explicit.

When adding or changing time conversion behavior, include tests for:

* `time.Time`
* supported string layouts
* byte-slice representations
* invalid time strings
* nullable time values
* pointer time values
* zero time values

Do not introduce locale-dependent or ambiguous time parsing without clear documentation.

---

## 🗺️ Slices and Maps

Slice and map mapping should preserve destination types and report conversion errors clearly.

Changes should consider:

* `nil` values
* empty values
* nested values
* element conversion
* map key conversion
* map value conversion
* JSON-backed strings or byte slices
* partial assignment on failure

Errors should include enough context to identify the failing element or key.

---

## ⚡ Performance

The mapper relies on reflection and metadata caching.

Performance changes should not compromise correctness.

When modifying reflection-heavy code:

* avoid unnecessary allocations
* preserve concurrency safety
* avoid repeated type inspection where metadata can be cached
* include benchmarks when claiming a performance improvement
* compare before and after results

Run benchmarks with:

```bash
go test -bench=. -benchmem ./...
```

Performance improvements should include representative mapping cases rather than only synthetic micro-operations.

---

## 📚 Documentation and Examples

Public helpers should be documented with practical examples.

Documentation should explain:

* accepted source values
* supported destination types
* pointer and `nil` behavior
* conversion errors
* struct tag behavior
* nullable values
* custom mapping behavior
* row scanning behavior

Examples should use small, realistic models and clearly fake data.

---

## 🎨 Code Style

Format Go code before submitting changes:

```bash
gofmt -w .
```

Keep code idiomatic and focused.

Prefer:

* small functions
* explicit errors
* clear conversion rules
* minimal exported APIs
* deterministic behavior
* tests for edge cases
* descriptive error messages

Avoid:

* silent failure
* hidden lossy conversion
* unnecessary reflection
* panic-based control flow
* broad implicit coercion
* unrelated refactoring in focused pull requests

---

## 🔍 Static Analysis

Run Go vet before submitting a pull request:

```bash
go vet ./...
```

Resolve warnings introduced by your changes.

Additional static-analysis tools may be used by the project CI configuration.

---

## 🔐 Security

Do not include credentials, production records, private data, tokens, or connection strings in:

* issues
* tests
* examples
* documentation
* commits

Use synthetic values in tests and examples.

Mapping code may process untrusted database or serialized input, so avoid changes that can cause:

* uncontrolled memory allocation
* reflection panics
* unsafe pointer operations
* silent numeric overflow
* unexpected mutation of shared values

---

## 🙋 Questions

If you are unsure about mapping behavior, conversion rules, or contribution scope, open an issue or ask in an existing discussion.

Thanks for contributing! 🚀
