<!-- TEMPLATE (EN) BEGIN: BADGES -->

[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/sure/release.yml?branch=main&label=BUILD)](https://github.com/yylego/sure/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/sure)](https://pkg.go.dev/github.com/yylego/sure)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/sure/main.svg)](https://coveralls.io/github/yylego/sure?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.26%2B-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/sure.svg)](https://github.com/yylego/sure/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/sure)](https://goreportcard.com/report/github.com/yylego/sure)

<!-- TEMPLATE (EN) CLOSE: BADGES -->

# sure: Add Assertions and Crash Handling to Existing Go Code

`sure` enhances existing Go code with assertions and crash handling. It asserts conditions and crashes when issues happen, improving issue management in code without adding repetitive checks.

---

<!-- TEMPLATE (EN) BEGIN: LANGUAGE NAVIGATION -->

## CHINESE README

[中文说明](README.zh.md)

<!-- TEMPLATE (EN) CLOSE: LANGUAGE NAVIGATION -->

## CREATION_IDEAS

[CREATION_IDEAS](internal/docs/CREATION_IDEAS.md)

---

## Introduction

`sure` is a code generation package that transforms existing Go code into assertion-enhanced versions. Instead of adding repetitive checks throughout the codebase, `sure` generates wrapping code with built-in assertion logic, making issue detection and handling seamless.

The package provides three distinct generators, each serving different code transformation needs:

- **sure_cls_gen**: Creates assertion-enabled class wrappers
- **sure_pkg_gen**: Generates assertion-enabled package wrappers
- **cls_stub_gen**: Produces singleton wrapping functions

---

## Core Features

🎯 **Three Assertion Modes**

- **Must**: Crash on issues (panic-based)
- **Soft**: Log warnings and continue execution
- **Omit**: Silent mode - ignore issues

⚡ **Automatic Code Generation**

- Transform existing code without modification
- Generate type-safe wrappers with assertions
- Keep function signatures, generic functions and variadic parameters

🔧 **Flexible Integration**

- Works with existing Go projects
- Generated code depends on the sure package alone
- Compatible with standard Go packages

📦 **Multiple Generation Strategies**

- Class-based: Wrap object methods
- Package-based: Wrap package functions
- Singleton-based: Wrap instance methods as package functions

---

## Benefits of sure

### Problem: Repetitive Issue Handling

Standard issue handling in Go requires repetitive checks:

```go
result, err := SomeOperation()
if err != nil {
    log.Printf("operation failed: %v", err)
    return err
}

data, err := AnotherOperation(result)
if err != nil {
    log.Printf("a second operation failed: %v", err)
    return err
}
```

This becomes verbose and repetitive across large codebases.

### Solution: Generated Assertion Wrappers

With `sure`, generate assertion-enabled wrappers:

```go
// Source method
func (c *Config) Read(path string) ([]byte, error)

// Generated wrapping (Must mode)
func (T *ConfigMust) Read(path string) (res []byte)

// Usage - crashes on issues, no hand-written checks needed
data := config.Must().Read("config.json")
```

The generated code handles assertions, enabling clean business logic.

---

## Package Overview

### `sure_cls_gen`: **Assertion-Enabled Class Generation**

**Purpose**: Creates wrapping classes from existing objects, embedding assertion logic in each method.

**Use Case**: When working with objects that have multiple methods returning issues, generate a wrapping class that handles each assertion.

**How It Works**:

1. Takes an existing struct type (a generic one such as `Box[T]` is not supported)
2. Scans the methods of that type in the source files
3. Generates one wrapping class with each mode, Must and Soft as the default
4. Each wrapping method drops the error returns and asserts them, while a method without errors gets forwarded as is

**Example**:

Source database client:

```go
type DB struct { }

func (db *DB) Connect(dsn string) error
func (db *DB) Query(sql string) (*Result, error)
func (db *DB) Close() error
```

Generated assertion wrapping:

```go
type DBMust struct {
    db *DB
}

func (db *DB) Must() *DBMust // entrance on the source type
func (T *DBMust) Connect(dsn string) // panics on issue
func (T *DBMust) Query(sql string) (res *Result) // panics on issue
func (T *DBMust) Close() // panics on issue
```

**Benefits**:

- No hand-written assertion code needed
- Type-safe wrappers
- Clean business logic code
- Consistent issue handling across methods

**Code Generation**:

See: [sure_cls_gen example](internal/examples/example_sure_cls_gen)

---

### `sure_pkg_gen`: **Assertion-Enabled Package Generation**

**Purpose**: Extracts functions from existing packages and generates new assertion-enabled package versions.

**Use Case**: When a package has multiple functions returning issues, generate a companion package with assertion versions.

**How It Works**:

1. Scans target package functions
2. Takes each exported function, including those without error returns
3. Generates new package with assertion wrappers
4. Maintains function signatures (minus issue returns)
5. Skips, with a warning, each function whose signature mentions an unexported type, since a distinct package cannot write that type

**Example**:

Source package functions:

```go
package config

func Load(path string) (*Config, error)
func Parse(data []byte) (*Config, error)
func Validate(cfg *Config) error
```

Generated assertion package:

```go
package config_must

func Load(path string) *Config // panics on issue
func Parse(data []byte) *Config // panics on issue
func Validate(cfg *Config) // panics on issue
```

**Benefits**:

- Entire package gets assertion versions
- No modification to source package
- Use assertion package when appropriate
- Mix and match with source package

**Code Generation**:

See: [sure_pkg_gen example](internal/examples/example_sure_pkg_gen)

---

### `cls_stub_gen`: **Singleton Wrapping Generation**

**Purpose**: Generates package-scope functions that wrap methods of a singleton instance.

**Use Case**: When working with singleton patterns, provide package-scope functions as convenient wrappers.

**How It Works**:

1. Takes a struct with methods (a generic one such as `Box[T]` is not supported)
2. Assumes a singleton instance exists
3. Generates package-scope functions
4. Each function delegates to singleton instance
5. Skips, with a warning, each method whose signature mentions an unexported type, since a distinct package cannot write that type

**Example**:

Singleton object with methods:

```go
type Logger struct { }

func (l *Logger) Debug(msg string)
func (l *Logger) Info(msg string)
func (l *Logger) Warn(msg string)
func (l *Logger) Error(msg string)

var defaultLogger = &Logger{}
```

Generated package functions:

```go
func Debug(msg string) {
    defaultLogger.Debug(msg)
}

func Info(msg string) {
    defaultLogger.Info(msg)
}

func Warn(msg string) {
    defaultLogger.Warn(msg)
}

func Error(msg string) {
    defaultLogger.Error(msg)
}
```

**Benefits**:

- Simple API - no instance needed
- Package-scope convenience functions
- Consistent with standard Go package design
- Maintains singleton pattern benefits

**Code Generation**:

See: [cls_stub_gen example](internal/examples/example_cls_stub_gen)

---

## Installation

```bash
go get github.com/yylego/sure
```

---

## Quick Start

### 1. Basic Class Wrapping Generation

```go
import "github.com/yylego/sure/sure_cls_gen"

// Generate assertion-wrapped classes into the output file
// Must and Soft come as the default, add Omit via MoreErrorHandlingModes(sure.OMIT)
cfg := &sure_cls_gen.ClassGenConfig{
    ClassGenOptions: sure_cls_gen.NewClassGenOptions(sourceRoot),
    PackageName:     "mypackage",
    OutputPath:      outputPath,
}

sure_cls_gen.GenerateClasses(cfg, originalObject)
```

### 2. Package Function Wrapping Generation

```go
import (
    "github.com/yylego/sure"
    "github.com/yylego/sure/sure_pkg_gen"
)

// Generate an assertion-enabled companion package next to the source
sure_pkg_gen.GenerateSurePackage(
    sourceRoot,
    sure.MUST,
    "source/package/path",
)
```

### 3. Singleton Wrapping Generation

```go
import "github.com/yylego/sure/cls_stub_gen"

// Generate package-scope wrapping into the output file
// The output file has to exist, else add .WithAllowFileCreation(true)
stubConfig := cls_stub_gen.NewStubGenConfig(projectPath, "api", outputPath)

cls_stub_gen.GenerateStubs(
    stubConfig,
    cls_stub_gen.NewStubParam(singletonInstance, "instance"),
)
```

---

## Usage Scenarios

### Scenario 1: Database Operations

Source code with repetitive checks:

```go
err := db.Connect(dsn)
if err != nil { return err }

result, err := db.Query(sql)
if err != nil { return err }

err = db.Close()
if err != nil { return err }
```

With `sure_cls_gen`:

```go
dbMust := db.Must()
dbMust.Connect(dsn)
result := dbMust.Query(sql)
dbMust.Close()
```

### Scenario 2: Configuration Management

Source code:

```go
cfg, err := config.Load("app.json")
if err != nil { return err }

err = config.Validate(cfg)
if err != nil { return err }
```

With `sure_pkg_gen`:

```go
cfg := config_must.Load("app.json")
config_must.Validate(cfg)
```

### Scenario 3: API Client Usage

Source singleton:

```go
client.SetEndpoint(url)
response, err := client.Get("/api/data")
```

With `cls_stub_gen`, no instance in sight, and each result comes back as the method returns it:

```go
SetEndpoint(url)
response, err := Get("/api/data")
```

---

## Imports and Build Constraints in Generated Files

### Imports move across without registration

The generators transcribe method signatures as text, so an outside type in a signature (such as `plumbing.Hash`) needs its import. The generators take those imports from the scanned file's import block, aliases included.

This matters because some imports cannot be deduced:

- an alias (`timekit "time"`) matches no package name
- `github.com/go-git/go-git/v5` is named `git`, and the path does not state the name

When the source package shares its name with one it imports, such as a package named `json` that imports `encoding/json`, the generated file imports the source package with an alias (`json0`).

Taking too much is safe: goimports drops what the generated code does not mention. When the finished code holds an import path that no scanned file and no registration has stated, the codegen stops and writes nothing, since such a path can have come from guesswork alone.

The scan excludes test files and the artifact this run is about to overwrite. Test methods have no place in production wrappings, and a past artifact's imports do not get handed down. Non-test output from protoc-gen-go, mockgen and such stays in the scan and gets wrapped as before.

Explicit registration through `ImportOptions` (`AddPkgPath` / `AddInferredObject`) remains in effect, and helps when a package appears in the generated code without appearing in the scanned sources, such as a custom exception handling package.

### Build constraint that keeps regeneration possible

A generated class lands in the same package as the test that regenerates it. Once a generated file stops compiling, its package stops compiling, and that test cannot run to replace the file.

Generated files state a build constraint that breaks the deadlock:

```go
//go:build !sure_generate
```

- **Standard build** (`go build ./...`): the generated file takes part as before
- **Regeneration** (`go test -tags=sure_generate`): the generated file drops out, so the codegen runs and overwrites the artifact

Put the matching directive above the test that regenerates. The first line keeps a plain `go test ./...` from rewriting the artifact while concurrent package tests read it:

```go
//go:build sure_generate || generate

package example

//go:generate go test -run ^TestGenerate$ -tags=sure_generate
func TestGenerate(t *testing.T) {
    // ...
}
```

When an artifact breaks:

```bash
go generate ./...
```

Use `WithNoBuildDirective()` to opt out of the constraint.

**Note 1**: a tagged test run compiles the whole test package too. When a test file in that package uses the generated API, state the same `//go:build !sure_generate` line on that test file too.

**Note 2**: the tag suits targeted regeneration, not whole-module builds. `sure_pkg_gen` emits standalone packages that the scanned package does not depend on, so it cannot deadlock and states no constraint.

---

## Log Location in Generated Files

A generated wrapping handles the error with `sure.Skip(1).Must(err)` (and likewise `Soft` and `Omit`), which skips the wrapping frame, so the log points at the line of business code that calls the wrapping. Code that wraps sure in one more function can use `sure.Skip(n)` too. A custom exception handling package, stated via `WithHandlerFuncReference("done")`, is called as it is, such as `done.Must(err)`, so its log points at the wrapping unless the package skips that frame itself.

---

## Best Practices

### Must Mode Scenarios

Use `sure.MUST` when:

- Issues are unrecoverable
- Application cannot continue with issues
- During initialization and setup
- In test code

### Soft Mode Scenarios

Use `sure.SOFT` when:

- Issues should be logged but not crash
- Smooth degradation is acceptable
- In production with fallback logic
- When monitoring issues without interruption

### Omit Mode Scenarios

Use `sure.OMIT` when:

- Issues are expected and acceptable
- Silent failure is desired
- When issues are handled elsewhere

---

## Relationship with Related Packages

`sure` is designed to complement the [done](https://github.com/yylego/done) package:

- **done**: Provides inline assertion functions (`done.Done()`, `done.VAE()`)
- **sure**: Generates wrapping code with built-in assertions

Use `done` when writing new code, use `sure` to wrap existing code.

**Example with done**:

```go
config := done.VAE(LoadConfig()).Nice()
```

**Example with sure**:

```go
config := config_must.Load("app.json") // generated wrapping
```

Both approaches reduce boilerplate, choose based on context.

---

## Examples

Comprehensive examples demonstrating each generation approach:

- [**sure_cls_gen Example**](internal/examples/example_sure_cls_gen) - Class wrapping generation
- [**sure_pkg_gen Example**](internal/examples/example_sure_pkg_gen) - Package wrapping generation
- [**cls_stub_gen Example**](internal/examples/example_cls_stub_gen) - Singleton wrapping generation

Each example includes:

- Source code setup
- Generation configuration
- Generated code output
- Usage demonstrations

---

<!-- TEMPLATE (EN) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 License

MIT License - see [LICENSE](LICENSE).

---

## 💬 Contact & Feedback

Contributions are welcome! Report bugs, suggest features, and contribute code:

- 🐛 **Mistake reports?** Open an issue on GitHub with reproduction steps
- 💡 **Fresh ideas?** Create an issue to discuss
- 📖 **Documentation confusing?** Report it so we can improve
- 🚀 **Need new features?** Share the use cases to help us understand requirements
- ⚡ **Performance issue?** Help us optimize through reporting slow operations
- 🔧 **Configuration problem?** Ask questions about complex setups
- 📢 **Follow project progress?** Watch the repo to get new releases and features
- 🌟 **Success stories?** Share how this package improved the workflow
- 💬 **Feedback?** We welcome suggestions and comments

---

## 🔧 Development

New code contributions, follow this process:

1. **Fork**: Fork the repo on GitHub (using the webpage UI).
2. **Clone**: Clone the forked project (`git clone https://github.com/yourname/repo-name.git`).
3. **Navigate**: Navigate to the cloned project (`cd repo-name`)
4. **Branch**: Create a feature branch (`git checkout -b feature/xxx`).
5. **Code**: Implement the changes, with tests on the main use cases
6. **Testing**: (Golang project) Ensure tests pass (`go test ./...`) and follow Go code style conventions
7. **Documentation**: Update documentation to support client-facing changes
8. **Stage**: Stage changes (`git add .`)
9. **Commit**: Commit changes (`git commit -m "Add feature xxx"`)
10. **Push**: Push to the branch (`git push origin feature/xxx`).
11. **PR**: Open a merge request on GitHub (on the GitHub webpage) with detailed description.

Please ensure tests pass and include relevant documentation updates.

---

## 🌟 Support

Welcome to contribute to this project via submitting merge requests and reporting issues.

**Project Support:**

- ⭐ **Give GitHub stars** if this project helps you
- 🤝 **Share with teammates** and (golang) programming friends
- 📝 **Write tech blogs** about development tools and workflows - we provide content writing support
- 🌟 **Join the ecosystem** - committed to supporting open source and the (golang) development scene

**Have Fun Coding with this package!** 🎉🎉🎉

<!-- TEMPLATE (EN) CLOSE: STANDARD PROJECT FOOTER -->
