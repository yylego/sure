// Package cls_stub_gen generates package scope function wrapping from singleton struct methods
// Auto creates stub functions that wrap singleton instance methods at package scope
// Makes access to singleton methods simple through clean package scope function calls
// Supports auto import management and configurable output paths, creating files as needed
//
// Package cls_stub_gen 从单例结构体方法生成包作用域函数包装
// 自动创建在包作用域包装单例实例方法的存根函数
// 通过简洁的包作用域函数调用使对单例方法的访问简单
// 支持自动导入管理和可配置输出路径，按需创建文件
package cls_stub_gen

import (
	"os"
	"slices"
	"strings"
	"time"

	"github.com/yylego/done"
	"github.com/yylego/formatgo"
	"github.com/yylego/must"
	"github.com/yylego/printgo"
	"github.com/yylego/sure"
	"github.com/yylego/sure/internal/utils"
	"github.com/yylego/syntaxgo/syntaxgo_ast"
	"github.com/yylego/syntaxgo/syntaxgo_astnorm"
	"github.com/yylego/syntaxgo/syntaxgo_reflect"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
)

// StubParam contains parameters to generate stub functions
// Combines object type info with operation namespace
// Used to define how to wrap singleton methods
//
// StubParam 包含生成存根函数的参数
// 组合对象类型信息和操作命名空间
// 用于定义如何包装单例方法
type StubParam struct {
	object             any    // Object type to wrap // 要包装的对象类型
	operationNamespace string // Namespace prefix on operations // 操作的命名空间前缀
}

// NewStubParam creates new stub generation config
// Takes object instance and namespace to use when calling methods
// Returns a new StubParam instance
//
// NewStubParam 创建新的存根生成配置
// 接受对象实例和调用方法时使用的命名空间
// 返回新的 StubParam 实例
func NewStubParam(object any, operationNamespace string) *StubParam {
	return &StubParam{
		object:             object,
		operationNamespace: operationNamespace,
	}
}

// StubGenConfig contains stub generation configuration settings
// Specifies source paths, target package name, and output settings
// Controls option to create new files when needed
//
// StubGenConfig 包含存根生成的配置设置
// 指定源路径、目标包名和输出设置
// 控制需要时创建新文件的选项
type StubGenConfig struct {
	SourceRootPath    string                             // Source code root path // 源代码根路径
	TargetPackageName string                             // Target package name // 目标包名
	ImportOptions     *syntaxgo_ast.PackageImportOptions // Import configuration // 导入配置
	OutputPath        string                             // Output file path // 输出文件路径
	AllowFileCreation bool                               // Allow creating new file if not exists // 当文件不存在时允许创建新文件
	GoBuildDirective  string                             // go:build directive on the generated file, blank falls back to sure.DirectiveSkipGenerate // 生成文件的 go:build 指令，留空则回退到 sure.DirectiveSkipGenerate

	// States if the config settled the build constraint question, which a blank GoBuildDirective cannot show on its own
	// Set via WithGoBuildDirective and WithNoBuildDirective, so a bare struct value leaves it false and picks up the default
	// See utils.PickGoBuildDirective
	//
	// 配置是否就"构建约束"这件事表过态——光看 GoBuildDirective 是空串分不出来
	// 由 WithGoBuildDirective 与 WithNoBuildDirective 置上，于是直接写结构体字面量时它为 false、从而吃到默认值
	// 详见 utils.PickGoBuildDirective
	directiveChosen bool
}

// NewStubGenConfig creates a StubGenConfig with the build constraint set
// A bare struct value reaches the same constraint through the fallback, so this shape states it up front instead of adding it
//
// The constraint counts here because the generated stubs and the test that makes them share one package, so a broken artifact takes that test down with it
// See sure.DirectiveSkipGenerate
//
// NewStubGenConfig 创建已设好构建约束的 StubGenConfig
// 直接写结构体字面量的配置会经由兜底拿到同一条约束，这种写法只是把它当场写明、而非多给一条约束
//
// 这里的约束很要紧：生成的存根与生成它的测试同住一个包，破损产物会把那个测试一并搞挂
// 参见 sure.DirectiveSkipGenerate
func NewStubGenConfig(sourceRootPath string, targetPackageName string, outputPath string) *StubGenConfig {
	return &StubGenConfig{
		SourceRootPath:    sourceRootPath,
		TargetPackageName: targetPackageName,
		OutputPath:        outputPath,
		GoBuildDirective:  sure.DirectiveSkipGenerate,
		directiveChosen:   true,
	}
}

// WithImportOptions sets the import configuration
// WithImportOptions 设置导入配置
func (cfg *StubGenConfig) WithImportOptions(importOptions *syntaxgo_ast.PackageImportOptions) *StubGenConfig {
	cfg.ImportOptions = importOptions
	return cfg
}

// WithAllowFileCreation lets the codegen create the output file when missing
// WithAllowFileCreation 允许生成器在输出文件缺失时创建它
func (cfg *StubGenConfig) WithAllowFileCreation(allowFileCreation bool) *StubGenConfig {
	cfg.AllowFileCreation = allowFileCreation
	return cfg
}

// WithGoBuildDirective sets the go:build directive written into generated files
// State a negated tag such as sure.DirectiveSkipGenerate, since a directive without the leading "!" would drop the artifact from each standard build instead
// WithGoBuildDirective 设置写入生成文件的 go:build 指令
// 要写取反的标签（如 sure.DirectiveSkipGenerate），因为漏掉开头的 "!" 会反过来让产物在每次普通构建里都被排除掉
func (cfg *StubGenConfig) WithGoBuildDirective(goBuildDirective string) *StubGenConfig {
	cfg.GoBuildDirective = goBuildDirective
	cfg.directiveChosen = true
	return cfg
}

// WithNoBuildDirective clears the directive so generated files state no constraint
// This is the one route to a blank constraint, since a config that said nothing on the topic falls back to sure.DirectiveSkipGenerate
// Choosing it gives up the escape hatch: once a generated file stops compiling, its package stops compiling, and the test inside cannot run to set it straight
// See sure.DirectiveSkipGenerate
//
// WithNoBuildDirective 清除指令，使生成文件不带任何构建约束
// 这是让约束为空的唯一途径，因为压根没表过态的配置会回退到 sure.DirectiveSkipGenerate
// 选它就等于放弃那道退路：生成文件一旦编译不过，它所在的包就编译不过，包里那个生成器测试也没法再跑起来修它
// 参见 sure.DirectiveSkipGenerate
func (cfg *StubGenConfig) WithNoBuildDirective() *StubGenConfig {
	cfg.GoBuildDirective = ""
	cfg.directiveChosen = true
	return cfg
}

// GenerateStubs creates package scope stub functions from singleton methods
// Scans source code and generates wrapping functions
// Writes formatted code to the specified output path
//
// GenerateStubs 从单例方法创建包级存根函数
// 扫描源代码并生成包装函数
// 将格式化的代码写入指定的输出路径
func GenerateStubs(config *StubGenConfig, stubParams ...*StubParam) {
	must.Nice(config.SourceRootPath)
	must.Nice(config.TargetPackageName)
	must.Nice(config.OutputPath)
	utils.MustRoot(config.SourceRootPath)

	// Signatures get transcribed as text, so the types inside need a stated origin: collect the imports of each source file along with the methods
	// 方法签名是当文本抄走的，抄来的类型得留着出处：取方法的同时把各源文件的导入收齐
	var allTuples utils.SourceMethodsTuples
	var tuplesList []utils.SourceMethodsTuples
	for _, param := range stubParams {
		typeName := utils.MustPlainTypeName(syntaxgo_reflect.GetTypeV3(param.object))
		tuples := utils.CollectReceiverMethods(config.SourceRootPath, typeName, config.OutputPath)
		allTuples = append(allTuples, tuples...)
		tuplesList = append(tuplesList, tuples)
	}
	sourceImports := allTuples.MergeSourceImports()

	var stubCodes []string
	var packageImports utils.SourceImports
	for idx, param := range stubParams {
		// The stubs share one file, so the name of the source package must not clash with the imports of each source file
		// 各存根写在同一个文件里，所以源包的引用名要避开全部源文件里的导入名
		packageName := syntaxgo_reflect.GetPkgNameV3(param.object)
		packageReference := sourceImports.PickPackageReference(packageName, "")
		packageImport := utils.NewPackageImport(syntaxgo_reflect.GetPkgPathV3(param.object), packageName, packageReference)
		if !slices.Contains(packageImports, packageImport) {
			packageImports = append(packageImports, packageImport)
		}
		stubCodes = append(stubCodes, generateStubCode(param, tuplesList[idx], packageReference))
	}

	ptx := printgo.NewPTX()
	ptx.Println("// Code generated using sure/cls_stub_gen. DO NOT EDIT.")
	ptx.Println("// This file was auto generated via github.com/yylego/sure")
	// The generated file and the test that makes it share one package, and that
	// shape can lock, which a build constraint undoes. See sure.DirectiveSkipGenerate
	// 生成文件与生成它的测试同住一个包，这个格局会卡住；构建约束就是那把钥匙。
	// 详见 sure.DirectiveSkipGenerate
	goBuildDirective := utils.PickGoBuildDirective(config.GoBuildDirective, config.directiveChosen, sure.DirectiveSkipGenerate)
	if goBuildLine := utils.FormatGoBuildDirective(goBuildDirective); goBuildLine != "" {
		ptx.Println()
		ptx.Println(goBuildLine)
		ptx.Println()
	}
	ptx.Println("// Generated from:", utils.GetGenPosFuncMark(1))
	ptx.Println("// ========== SURE:DO-NOT-EDIT-SECTION:END ==========")
	ptx.Println()
	ptx.Println("package", config.TargetPackageName)
	// The taken imports form a block beside the one injected beneath, since Go
	// accepts more than one import declaration in a file. Anything unused gets
	// pruned once goimports runs, so taking too much is safe
	// 取来的导入自成一段，与下面注入的那段并存，因为 Go 允许一个文件有多段导入声明。
	// 用不上的会被 goimports 剪掉，所以取多了无妨
	if importBlock := sourceImports.FormatImportBlock(); importBlock != "" {
		ptx.Println(importBlock)
	}
	if importBlock := packageImports.FormatImportBlock(); importBlock != "" {
		ptx.Println(importBlock)
	}
	ptx.Println(strings.Join(stubCodes, "\n"))

	importOptions := syntaxgo_ast.NewPackageImportOptions()
	if config.ImportOptions != nil {
		for _, pkgPath := range config.ImportOptions.GetPkgPaths() {
			// The source package has its import above, which can state an alias
			// 源包的导入已经写在上面，而且可能带着别名
			if !slices.Contains(packageImports.Paths(), pkgPath) {
				importOptions.AddPkgPath(pkgPath)
			}
		}
	}

	// Inject import statements into code
	// 将导入语句注入到代码中
	source := done.VAE(importOptions.InjectImports(ptx.Bytes())).Nice()

	zaplog.LOG.Debug("Import statements injected into source code", zap.Int("bytes", len(source)))

	// Measure code formatting time
	// 测量代码格式化时间
	sinceTime := time.Now()

	// Format the code, which runs goimports too: it prunes each import the code does not mention
	// It can also add one it thinks the code wants — that guessed add is what MustKnownImports beneath catches
	// 格式化代码，这一步会连 goimports 一起跑：代码里没提到的导入会被剪掉
	// 它也可能把自认为该有的"猜着加"进来——下面的 MustKnownImports 拦的正是这种猜测
	newSource := done.VAE(formatgo.FormatBytes(source)).Nice()

	// An import in the output with no source file and no registration behind it
	// has to be guesswork, so stop at this point and write nothing
	// 成品里若冒出既非源文件、也非调用方登记的导入声明，那只能是猜出来的，就此打住不写盘
	utils.MustKnownImports(newSource, slices.Concat(sourceImports.Paths(), packageImports.Paths(), importOptions.GetPkgPaths()))

	// Write formatted code to output path
	// 将格式化的代码写入输出路径
	duration := time.Since(sinceTime)
	zaplog.LOG.Debug("Source code formatting completed", zap.Duration("cost", duration), zap.Int("bytes", len(newSource)))
	if config.AllowFileCreation {
		// Allow new file creation, but might write to wrong location if misconfigured
		// 允许创建新文件，但如果配置错误可能写入错误位置
		zaplog.LOG.Warn("Writing to target source path with file creation enabled", zap.String("path", config.OutputPath))
	} else {
		// Recommended: create file first to ensure correct location
		// 推荐：先创建文件以确保位置正确
		utils.MustFile(config.OutputPath) // Require target file to exist // 要求目标文件必须存在
	}
	done.Done(os.WriteFile(config.OutputPath, newSource, 0644))
	zaplog.LOG.Info("Stub functions generation complete", zap.String("output", config.OutputPath))
}

// generateStubCode generates the package scope functions that wrap the methods of one object
// Skips, with a warning, each method whose signature mentions an unexported type, since the target package cannot write that signature
// packageReference is the name the generated file uses to reach the source package. A namespace such as "demo.NODE" that starts with the package name follows it
// Returns the code ahead of gofmt
//
// generateStubCode 生成包装单个对象各方法的包级函数
// 签名里提到未导出类型的方法会跳过并告警，因为目标包写不出那样的签名
// packageReference 是生成的文件引用源包时用的名字，以包名开头的命名空间（如 "demo.NODE"）跟着换成它
// 返回的是还没经过 gofmt 的代码
func generateStubCode(stubParam *StubParam, sourceMethodsTuples utils.SourceMethodsTuples, packageReference string) string {
	operationNamespace := stubParam.operationNamespace
	if name, found := strings.CutPrefix(operationNamespace, syntaxgo_reflect.GetPkgNameV3(stubParam.object)+"."); found {
		operationNamespace = packageReference + "." + name
	}

	ptx := printgo.NewPTX()

	for _, sourceMethodsTuple := range sourceMethodsTuples {
		sourceCode := sourceMethodsTuple.SourceCode
		// The list holds exported methods alone, since code in a distinct package cannot invoke the rest
		// 列表里只有导出方法，未导出的方法跨包调用不到
		for _, methodFunction := range sourceMethodsTuple.MethodList {
			methodName := methodFunction.Name.Name
			if names := utils.CollectUnexportedNames(methodFunction.Type); len(names) > 0 {
				zaplog.LOG.Warn("Skipping a method whose signature mentions unexported names", zap.String("method", methodName), zap.Strings("names", names))
				continue
			}

			// The stub invokes the method through the namespace, so no input can hide that name
			// 存根要通过命名空间调用方法，所以参数不能遮住这个名字
			methodParameters := syntaxgo_astnorm.GetSimpleArgElements(methodFunction.Type.Params.List, sourceCode)
			utils.SettleParamNames(methodParameters, map[string]bool{utils.RootName(operationNamespace): true})
			for _, elem := range methodParameters {
				elem.AdjustTypeWithPackage(packageReference, nil, sourceCode)
			}

			var returnValues = make(syntaxgo_astnorm.NameTypeElements, 0)
			if methodFunction.Type.Results != nil {
				returnValues = syntaxgo_astnorm.GetSimpleResElements(methodFunction.Type.Results.List, sourceCode)
				for _, elem := range returnValues {
					elem.AdjustTypeWithPackage(packageReference, nil, sourceCode)
				}
			}

			ptx.Println(`func ` + methodName + `(` +
				methodParameters.FormatNamesWithKinds().MergeParts() +
				`)` + `(` +
				strings.Join(returnValues.Kinds(), ",") +
				`) {`)

			methodInvocationStatement := operationNamespace + `.` + methodName + `(` + methodParameters.GenerateFunctionParams().MergeParts() + `)`
			if len(returnValues) > 0 {
				ptx.Println("return " + methodInvocationStatement)
			} else {
				ptx.Println(methodInvocationStatement)
			}

			ptx.Println("}")
		}
	}
	return ptx.String()
}
