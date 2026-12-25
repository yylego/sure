# Contributing to sure / 为 sure 贡献

Thanks to you, taking an interest in improving `sure`! This guide covers how to build, test, and structure a change.

感谢你有意改进 `sure`！构建、测试与组织改动的方法见下面的说明。

---

## Before you start / 动手之前

- `sure` targets the Go version declared in `go.mod`. Use a toolchain that matches / postdates it. / `sure` 面向 `go.mod` 声明的 Go 版本，请使用相符或更新的工具链。
- The generators are **package-driven and invoked from tests** — there is no CLI executable. Each `TestGenerate` in `internal/examples/**` regenerates its own output on `make generate`; a plain `go test ./...` leaves the output as it is, then compiles and tests it. / 生成器是**库驱动、从测试触发**的，没有 CLI 可执行文件。`internal/examples/**` 下的每个 `TestGenerate` 在执行 `make generate` 时重新生成自己的产物；普通的 `go test ./...` 不改动产物，只编译并测试它们。

## Build & test / 构建与测试

```bash
go build ./...
go test ./...        # quick / 快速
make test            # complete: -race -cover -bench, mirrors CI / 全量：与 CI 一致
golangci-lint run    # lint / 静态检查
```

When you change a codegen, **regenerate the examples and commit the updated output** (`make generate` rewrites the `gen.go` / `*_must.go` files), then run `go test ./...`. Review the `git diff` of generated files as part of the change — it is the clearest evidence the codegen keeps on producing compilable code.

当你改动生成器时，**请重新生成示例并提交更新后的产物**（`make generate` 会重写 `gen.go` / `*_must.go` 等文件），再跑一遍 `go test ./...`。把生成文件的 `git diff` 作为改动的一部分来审查——这是"生成器仍产出可编译代码"最直接的证据。

## The three generators / 三个生成器

- `sure_cls_gen` — wraps a struct's methods into one wrapping type from each mode (generated into the same package). / 把结构体方法包装成按模式区分的包装类型（生成到同一个包）。
- `sure_pkg_gen` — wraps a package's exported functions into a sibling package (imports the source package, so types are package-qualified). / 把包的导出函数包装到兄弟包（导入源包，故类型需加包前缀）。
- `cls_stub_gen` — wraps singleton methods into package-scope delegating functions. / 把单例方法包装成包作用域的委托函数。

Shared code-generation helpers (preserving imports and collecting recv methods) live in `internal/utils` — fixing there is best, since each of the three codegens benefits.

共享的代码生成助手（导入搬运、接收者方法收集）在 `internal/utils`——优先在那里修复，让三个生成器共同受益。

## Code style / 代码风格

- Do not ignore errors (no `_, _ =` discards); assert with `must` / `rese` / `done` where an error is indeed unexpected. / 不忽略错误（别用 `_,_=` 丢弃）；确实不该出错处用 `must` / `rese` / `done` 断言。
- Backward compatibility is not promised: when a new design replaces an old one, remove the old API along with its tests and docs, and describe the change in the commit message. / 不承诺向后兼容：新设计取代旧设计时，把旧接口连同它的测试、文档一起删掉，并在提交信息里写明改动。
- Add a regression test on each bug getting fixed (see `sure_cls_gen/cls_gen_test.go` — the `t.TempDir()` + `require` style). / 修 bug 请补回归测试（风格参考 `sure_cls_gen/cls_gen_test.go`）。
- `gofmt` / `goimports` clean, and `golangci-lint run` clean. / 保持 `gofmt`/`goimports` 整洁，`golangci-lint run` 无告警。

## Submitting / 提交

Open a PR against `main` with a description of what changed and what makes it needed. CI runs lint, multi-version tests, `govulncheck`, and CodeQL.

向 `main` 发起 PR，并说明改动内容和这样改的原因。CI 会跑 lint、多版本测试、`govulncheck` 与 CodeQL。
