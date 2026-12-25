// Shared code-generation helpers used across the sure generators.
// Holds the source scan, the naming of inputs, and the build constraint, so the codegens share one implementation.
//
// sure 各生成器共用的代码生成助手。
// 收纳源码扫描、参数取名与构建约束，让各生成器共用一份实现。
package utils

import (
	"go/ast"
	"go/build"
	"go/build/constraint"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/yylego/done"
	"github.com/yylego/erero"
	"github.com/yylego/rese"
	"github.com/yylego/sure"
	"github.com/yylego/syntaxgo/syntaxgo_ast"
	"github.com/yylego/syntaxgo/syntaxgo_astnorm"
	"github.com/yylego/syntaxgo/syntaxgo_search"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
)

// FormatModeStatement writes the statement a generated wrapping uses to handle an exception
// With the sure package as pkgRef it writes sure.Skip(1).Must(err), skipping the wrapping frame,
// so the log points at the code that invokes the wrapping. A custom package is invoked as it is, pkgRef.Must(err),
// and its log points at the wrapping unless the package skips that frame itself
//
// FormatModeStatement 写出生成的包装函数处理错误用的那条语句
// 处理包是 sure 时写成 sure.Skip(1).Must(err)，跳过包装函数这一帧，日志就指向调用包装函数的代码；
// 自定义处理包原样调用 pkgRef.Must(err)，除非它自己跳过包装函数这一帧，否则日志指向包装函数
func FormatModeStatement(pkgRef string, mode sure.ErrorHandlingMode, errName string) string {
	if pkgRef == sure.GetPkgName() {
		pkgRef += ".Skip(1)"
	}
	return pkgRef + "." + string(mode) + "(" + errName + ")"
}

// UniqueName returns base when it is free, otherwise base with the smallest
// numeric suffix that is not yet taken. Shared across the codegens to keep
// synthesized names (arg/res/err) from clashing with genuine input names in
// the generated wrapping.
//
// UniqueName 在 base 未被占用时原样返回，否则加最小的、尚未占用的数字后缀。
// 供各生成器共用，让合成名（arg/res/err）不与包装函数里真实的形参名撞车。
func UniqueName(base string, used map[string]bool) string {
	if !used[base] {
		return base
	}
	for n := 0; ; n++ {
		candidate := base + strconv.Itoa(n)
		if !used[candidate] {
			return candidate
		}
	}
}

// RootName returns the leading segment of a reference: "demo" from "demo.NODE", "demo" from "demo"
// That segment is the name the generated code has to reach, so no input and no result can take the same name
//
// RootName 返回引用的头一段："demo.NODE" 得到 "demo"，"demo" 得到 "demo"
// 生成的代码要靠这个标识符找到目标，所以参数和返回值都不能与它同名
func RootName(reference string) string {
	rootName, _, _ := strings.Cut(reference, ".")
	return rootName
}

// SettleNames picks the names of a wrapping's inputs, in sequence, and adds each one to takenNames
// takenNames comes in holding the names the wrapping text refers to, such as the source package and the exception handling package
//
// An input named the same as one of those hides it: in `func Load(config string) { config.Load(config) }` the package is out of reach
// Such an input gains a numeric suffix. A blank name, "_" included, takes the position instead, as "arg0" / "arg1", since the wrapping passes each input on and "_" cannot get read back
//
// SettleNames 依次定下包装函数各参数的名字，并把它们加进 takenNames
// 传入的 takenNames 装着包装代码自己要引用的名字，比如源包和错误处理包
//
// 参数与这些名字相同就会把它们遮住：`func Load(config string) { config.Load(config) }` 里已经够不着那个包
// 这样的参数加数字后缀。没有名字或叫 "_" 的参数按位置取名 "arg0" / "arg1"，因为包装要把每个参数传下去，而 "_" 读不回来
func SettleNames(names []string, takenNames map[string]bool) []string {
	usedNames := make(map[string]bool, len(names)+len(takenNames))
	for name := range takenNames {
		usedNames[name] = true
	}
	for _, name := range names {
		usedNames[name] = true
	}
	settledNames := make([]string, 0, len(names))
	for idx, name := range names {
		if name == "" || name == "_" {
			name = UniqueName("arg"+strconv.Itoa(idx), usedNames)
		} else if takenNames[name] {
			name = UniqueName(name, usedNames)
		}
		usedNames[name] = true
		settledNames = append(settledNames, name)
	}
	for _, name := range settledNames {
		takenNames[name] = true
	}
	return settledNames
}

// SettleParamNames runs SettleNames on extracted params and writes the names back
// SettleParamNames 对提取出的参数执行 SettleNames，并把名字写回去
func SettleParamNames(params syntaxgo_astnorm.NameTypeElements, takenNames map[string]bool) {
	names := make([]string, 0, len(params))
	for _, param := range params {
		names = append(names, param.Name)
	}
	for idx, name := range SettleNames(names, takenNames) {
		params[idx].Name = name
	}
}

// CollectUnexportedNames returns the unexported names of the source package that a signature mentions
// Code in a distinct package can invoke such a function, yet has no means to write its signature, so no wrapping can exist there
//
// CollectUnexportedNames 返回签名里提到的、源包未导出的名字
// 别的包能调用这样的函数，却写不出它的签名，所以那边没法有对应的包装
func CollectUnexportedNames(funcType *ast.FuncType) []string {
	typeParamNames := make(map[string]bool)
	if funcType.TypeParams != nil {
		for _, field := range funcType.TypeParams.List {
			for _, ident := range field.Names {
				typeParamNames[ident.Name] = true
			}
		}
	}
	var names []string
	var inspect func(node ast.Node) bool
	inspect = func(node ast.Node) bool {
		switch item := node.(type) {
		case *ast.SelectorExpr: // An outside type states its package // 外部类型自带包名
			return false
		case *ast.Field: // Look at the type and skip the names // 只看类型，不看字段名和参数名
			ast.Inspect(item.Type, inspect)
			return false
		case *ast.Ident:
			if item.IsExported() || typeParamNames[item.Name] || types.Universe.Lookup(item.Name) != nil {
				return false
			}
			if !slices.Contains(names, item.Name) {
				names = append(names, item.Name)
			}
		}
		return true
	}
	ast.Inspect(funcType, inspect)
	return names
}

// PickGoBuildDirective settles which build constraint a run writes, using fallbackDirective when the config said nothing on the topic
// directiveChosen states if the config made a deliberate choice, which a blank goBuildDirective cannot show on its own
//
// The blank string carries two intents at once, and splitting those apart is the whole point
// A config built as a bare struct value leaves the field blank because no one gave it a thought, and giving such a run no constraint takes the escape hatch out on accident
// A config that reached WithNoBuildDirective leaves it blank on purpose, and that choice has to stand
// Reading the first blank as "use the fallback" and the second as "write none" serves both, so each codegen defaults the same regardless of which shape built its config
//
// PickGoBuildDirective 定下本次生成要写哪条构建约束；配置压根没表态时用 fallbackDirective 顶上
// directiveChosen 表示配置是否明确表过态——光看 goBuildDirective 是空串，是分不出来的
//
// 空串这一个值，调用方可能怀着两种截然不同的意图，把它们分开正是本函数的全部意义
// 直接写结构体字面量的配置，该字段是空的，因为根本没人想过这件事；这种情况下不写约束，等于稀里糊涂抽掉退路
// 而调用过 WithNoBuildDirective 的配置，那个空是特意留的，这个答复必须算数
// 把"空且没表态"读成"用兜底值"、把"特意清空"读成"就是不写"，两边都能照顾到；各生成器也就不必管配置是用哪种写法造出来的，默认行为一致
func PickGoBuildDirective(goBuildDirective string, directiveChosen bool, fallbackDirective string) string {
	if goBuildDirective == "" && !directiveChosen {
		return fallbackDirective
	}
	return goBuildDirective
}

// FormatGoBuildDirective renders a build constraint line, blank when none is set
// Accepts both "!tag" and "//go:build !tag" spellings
// Stops the run when the result is no build constraint Go can read
//
// The line belongs above the package clause with a blank line beneath it, since
// that is the spot Go inspects when it wants a build constraint
//
// The check earns its place because Go stays silent about it and this codegen would too
// A line such as "//go:build //go:build!x" (what a value that holds its own prefix without the space renders into) reads as a plain comment to the parse step
// So the generated file formats and gets written, and go build then rejects the whole package
// Stopping at this point names the misconfigured directive instead
//
// FormatGoBuildDirective 渲染一行构建约束；没配置指令时返回空串
// "!tag" 和 "//go:build !tag" 两种写法都接受
// 当渲染结果不是 Go 能读懂的构建约束时把流程停住
//
// 这一行要放在 package 子句之前、后面空一行，因为那才是 Go 认构建约束的位置
//
// 这道检查值得加，因为不加的话 Go 和本生成器都不会吭声
// 像 "//go:build //go:build!x" 这种行（传进来的值自带前缀却少个空格时就会拼成这样），在解析器眼里只是条普通注释
// 于是生成文件照样格式化、照样落盘，然后 go build 把整个包否掉
// 就此停住，还能把配错的那个指令指名道姓地报出来
func FormatGoBuildDirective(goBuildDirective string) string {
	if goBuildDirective == "" {
		return ""
	}
	const goBuildPrefix = "//go:build "
	goBuildLine := goBuildDirective
	if !strings.HasPrefix(goBuildLine, goBuildPrefix) {
		goBuildLine = goBuildPrefix + goBuildLine
	}
	if !constraint.IsGoBuild(goBuildLine) {
		panic(erero.Errorf("cannot use %q as a go:build directive: %q is no build constraint line", goBuildDirective, goBuildLine))
	}
	if _, err := constraint.Parse(goBuildLine); err != nil {
		panic(erero.WithMessagef(err, "cannot use %q as a go:build directive", goBuildDirective))
	}
	return goBuildLine
}

// ListSourceFiles returns the paths of the .go files beneath root that a codegen reads, in name sequence
// Leaves out test files, the artifact about to get written (outputPath, blank when there is none), and files the present build leaves out
//
// The build check follows go build: open_linux.go and open_windows.go state the same function, and reading both gives two wrappings with one name
// Each platform has its own twin with the same signature, so the wrapping made from the present one suits each platform
//
// ListSourceFiles 按文件名顺序返回 root 下生成器要读的 .go 文件路径
// 不含测试文件、即将写入的产物（outputPath，没有就传空串），以及当前构建不包含的文件
//
// 是否属于当前构建，判法与 go build 一致：open_linux.go 和 open_windows.go 写着同一个函数，两个都读就会生成两个同名包装
// 各平台都有签名相同的那一份，所以照当前平台这份生成的包装处处能用
func ListSourceFiles(root string, outputPath string) []string {
	var paths []string
	for _, item := range done.VAE(os.ReadDir(root)).Done() {
		name := item.Name()
		// A DIR name can end in .go too, and reading it as a file stops the run
		// 目录名也可能以 .go 结尾，把它当文件读会让流程崩掉
		if item.IsDir() || filepath.Ext(name) != ".go" || strings.HasSuffix(name, "_test.go") {
			continue
		}
		path := filepath.Join(root, name)
		// Ask before the read: a broken artifact would take down the run that exists to replace it. See IsOutputFile
		// 在读之前就问：破损产物会把"原本要来替换它"的这一趟直接搞挂。详见 IsOutputFile
		if IsOutputFile(path, outputPath) {
			continue
		}
		if !rese.V1(build.Default.MatchFile(root, name)) {
			zaplog.LOG.Info("Skipping a source file outside the present build", zap.String("path", path))
			continue
		}
		paths = append(paths, path)
	}
	return paths
}

// CollectReceiverMethods scans the source files beneath root and gathers the exported methods
// whose receiving type is typeName, pairing each file's source with its matched
// method declarations and with that file's imports.
//
// CollectReceiverMethods 扫描 root 下的源文件，收集接收者类型为 typeName 的导出方法，
// 把每个文件的源码、其命中的方法声明、以及该文件的导入配对在一起。
func CollectReceiverMethods(root string, typeName string, outputPath string) SourceMethodsTuples {
	tuples := make(SourceMethodsTuples, 0)
	for _, path := range ListSourceFiles(root, outputPath) {
		sourceCode := done.VAE(os.ReadFile(path)).Done()

		astBundle := done.VCE(syntaxgo_ast.NewAstBundleV1(sourceCode)).Nice()
		astFile, _ := astBundle.GetBundle()

		methodList := syntaxgo_search.ExtractFunctionsByReceiverName(
			syntaxgo_search.ExtractFunctions(astFile),
			typeName,
			true,
		)
		if len(methodList) == 0 {
			continue
		}

		tuples = append(tuples, &SourceMethodsTuple{
			Path:       path,
			SourceCode: sourceCode,
			MethodList: methodList,
			// Take this file's imports along: signatures get transcribed as text,
			// so the types inside need a stated origin, else downstream has to
			// guess. See the package note in source_imports.go
			// 连同本文件的导入一起取走：签名是当文本抄走的，抄来的类型得留着出处，
			// 否则下游只能靠猜。详见 source_imports.go 的包内说明
			SourceImports: CollectFileImports(astFile),
		})
	}
	if len(tuples) == 0 {
		// A wrapping with no methods in it is almost sure a mistake, so speak up instead of writing it in silence
		// 一个方法都没有的包装几乎肯定是哪里出错，出声说明，而不是默默写出来
		zaplog.LOG.Warn("No exported methods with this recv type in the source root", zap.String("type", typeName), zap.String("root", root))
	}
	return tuples
}
