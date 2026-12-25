// Package sure_cls_gen generates Go classes with embedded exception handling assertions
// Creates wrapping classes from existing objects with Must and Soft exception handling modes
// Auto scans source code using AST analysis and generates assertion-wrapped methods
// Supports custom exception handling functions and configurable method context names
//
// Package sure_cls_gen 生成带有嵌入异常处理断言的 Go 类
// 从现有对象创建带有 Must 和 Soft 异常处理模式的包装类
// 自动扫描源代码使用 AST 分析并生成带断言包装的方法
// 支持自定义异常处理函数和可配置的方法上下文名称
package sure_cls_gen

import (
	"os"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/yylego/done"
	"github.com/yylego/erero"
	"github.com/yylego/formatgo"
	"github.com/yylego/must"
	"github.com/yylego/printgo"
	"github.com/yylego/sure"
	"github.com/yylego/sure/internal/utils"
	"github.com/yylego/syntaxgo/syntaxgo_ast"
	"github.com/yylego/syntaxgo/syntaxgo_astnode"
	"github.com/yylego/syntaxgo/syntaxgo_astnorm"
	"github.com/yylego/syntaxgo/syntaxgo_reflect"
	"github.com/yylego/tern/zerotern"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
)

// ClassGenConfig contains the configuration of class generation
// Specifies generation options, package name, imports and output path
// Combines settings needed to generate assertion-wrapped classes
//
// ClassGenConfig 包含类生成的配置
// 指定生成选项、包名、导入和输出路径
// 组合生成带断言包装类所需的设置
type ClassGenConfig struct {
	ClassGenOptions *ClassGenOptions                   // Generation options // 生成选项
	PackageName     string                             // Target package name // 目标包名
	ImportOptions   *syntaxgo_ast.PackageImportOptions // Import configuration // 导入配置
	OutputPath      string                             // Output file path // 输出文件路径
}

// GenerateClasses creates assertion-wrapped classes from given objects
// Auto generates code with exception handling based on configuration settings
// Writes formatted code to the output path specified in config
//
// GenerateClasses 从给定对象创建带断言包装的类
// 根据配置设置自动生成带有异常处理的代码
// 将格式化的代码写入配置中指定的输出路径
func GenerateClasses(cfg *ClassGenConfig, objects ...any) {
	options := cfg.ClassGenOptions
	must.Nice(options.SourceRootPath)
	must.Nice(cfg.PackageName)
	must.Nice(cfg.OutputPath)
	utils.MustRoot(options.SourceRootPath)

	objectTypes := make([]reflect.Type, 0, len(objects))
	for _, object := range objects {
		objectType := syntaxgo_reflect.GetTypeV3(object)
		utils.MustPlainTypeName(objectType)
		objectTypes = append(objectTypes, objectType)
	}
	mustDistinctClassNames(options, objectTypes)

	// Signatures get transcribed as text, so the types inside need a stated origin: collect the imports of each source file along with the methods
	// 方法签名是当文本抄走的，抄来的类型得留着出处：取方法的同时把各源文件的导入收齐
	var allTuples utils.SourceMethodsTuples
	var classCodes []string
	for _, objectType := range objectTypes {
		tuples := utils.CollectReceiverMethods(options.SourceRootPath, objectType.Name(), cfg.OutputPath)
		allTuples = append(allTuples, tuples...)
		for _, errorHandlingMode := range options.GetErrorHandlingModes() {
			classCodes = append(classCodes, generateClassCode(options, objectType, tuples, errorHandlingMode))
		}
	}
	sourceImports := allTuples.MergeSourceImports()

	ptx := printgo.NewPTX()
	ptx.Println("// Code generated using sure/sure_cls_gen. DO NOT EDIT.")
	ptx.Println("// This file was auto generated via github.com/yylego/sure")
	// The generated file and the test that makes it share one package, and that
	// shape can lock, which a build constraint undoes. Set as the default, dropped
	// with WithNoBuildDirective. See sure.DirectiveSkipGenerate
	// 生成文件与生成它的测试同住一个包，这个格局会卡住；构建约束就是那把钥匙。
	// 默认带上，可用 WithNoBuildDirective 去掉。详见 sure.DirectiveSkipGenerate
	goBuildDirective := utils.PickGoBuildDirective(options.GoBuildDirective, options.directiveChosen, sure.DirectiveSkipGenerate)
	if goBuildLine := utils.FormatGoBuildDirective(goBuildDirective); goBuildLine != "" {
		ptx.Println()
		ptx.Println(goBuildLine)
		ptx.Println()
	}
	ptx.Println("// Generated from:", utils.GetGenPosFuncMark(1))
	ptx.Println("// ========== SURE:DO-NOT-EDIT-SECTION:END ==========")
	ptx.Println()
	ptx.Println("package", cfg.PackageName)
	// The taken imports form a block beside the one injected beneath, since Go
	// accepts more than one import declaration in a file. Anything unused gets
	// pruned once goimports runs, so taking too much is safe
	// 取来的导入自成一段，与下面注入的那段并存，因为 Go 允许一个文件有多段导入声明。
	// 用不上的会被 goimports 剪掉，所以取多了无妨
	if importBlock := sourceImports.FormatImportBlock(); importBlock != "" {
		ptx.Println(importBlock)
	}
	ptx.Println(strings.Join(classCodes, "\n"))

	// Read what callers registered into a fresh set instead of writing into it, since the lines beneath add paths
	// A config handed to more than one run would otherwise keep on collecting those, which widens the set MustKnownImports treats as stated in silence — the guard against a guessed import goes slack
	// GetPkgPaths flattens registered types and objects into paths beforehand
	// 把调用方的登记读进一份新的集合，而不是往它里面写，因为下面几行会往里加路径
	// 同一份配置跑第二趟就会一直累积，等于把 MustKnownImports 认定的"已写明"名单悄悄放宽——那道拦截"猜出来的导入声明"的守卫随之失效
	// GetPkgPaths 已把登记的类型与对象摊平成路径
	importOptions := syntaxgo_ast.NewPackageImportOptions()
	if cfg.ImportOptions != nil {
		importOptions.AddPkgPaths(cfg.ImportOptions.GetPkgPaths())
	}
	if options.HandlerFuncReference != "" {
		zaplog.LOG.Debug("Using a custom exception handling reference", zap.String("reference", options.HandlerFuncReference))
	} else {
		// Use default Must and Soft functions, add package reference to help code formatting
		// 使用默认的 Must 和 Soft 函数，补充包引用以帮助代码格式化
		importOptions.AddInferredObject(syntaxgo_reflect.GetObject[sure.ErrorHandlingMode]())
	}

	// Inject import statements into code
	// 将导入语句注入到代码中
	source := done.VAE(importOptions.InjectImports(ptx.Bytes())).Nice()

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
	utils.MustKnownImports(newSource, slices.Concat(sourceImports.Paths(), importOptions.GetPkgPaths()))

	// Write formatted code to output path
	// 将格式化的代码写入输出路径
	duration := time.Since(sinceTime)
	zaplog.LOG.Debug("Source code formatting completed", zap.Duration("cost", duration), zap.Int("bytes", len(newSource)))
	done.Done(os.WriteFile(cfg.OutputPath, newSource, 0644))
	zaplog.LOG.Info("Classes generation complete", zap.String("output", cfg.OutputPath), zap.Int("objects", len(objects)))
}

// mustDistinctClassNames stops the run when two generated classes take one name, and when one takes the name of a wrapped type
// WithNewClassName states one exact name, so it suits one object with one mode, while the default comes with two modes
// The code would format and get written, and the package would then stop compiling, so name the clash at this point
//
// mustDistinctClassNames 当两个生成的类同名、或与被包装的类型同名时把流程停住
// WithNewClassName 直接指定一个类名，只适合一个对象配一种模式，而默认就有两种模式
// 不拦的话代码照样格式化、照样落盘，然后整个包编译不过，所以就此点名报出来
func mustDistinctClassNames(options *ClassGenOptions, objectTypes []reflect.Type) {
	takenNames := make(map[string]bool)
	for _, objectType := range objectTypes {
		takenNames[objectType.Name()] = true
	}
	for _, objectType := range objectTypes {
		for _, errorHandlingMode := range options.GetErrorHandlingModes() {
			className := options.GenerateNewClassName(objectType, errorHandlingMode)
			if takenNames[className] {
				panic(erero.Errorf("cannot generate class %q from type %s in mode %s: the name is taken; WithNewClassName suits one object with one mode", className, objectType.Name(), errorHandlingMode))
			}
			takenNames[className] = true
		}
	}
}

// generateClassCode generates one wrapping class: the struct, its entrance on the source type, and the wrapped methods
// Returns the code ahead of gofmt
//
// generateClassCode 生成一个包装类：结构体、源类型上的入口方法，以及包装后的各个方法
// 返回的是还没经过 gofmt 的代码
func generateClassCode(options *ClassGenOptions, objectType reflect.Type, sourceMethodsTuples utils.SourceMethodsTuples, errorHandlingMode sure.ErrorHandlingMode) string {
	// 接收者变量名：优先用配置值，否则用源方法探测到的名字，再退到 "T"。
	receiverVariableName := zerotern.VF(options.ReceiverVariableName, func() string {
		return zerotern.VV(sourceMethodsTuples.GetReceiverVariableName(), "T")
	})
	handlerReference := zerotern.VF(options.HandlerFuncReference, sure.GetPkgName)

	newClassName := options.GenerateNewClassName(objectType, errorHandlingMode)

	ptx := printgo.NewPTX()
	ptx.Println(`type ` + newClassName + ` struct{` + receiverVariableName + ` *` + objectType.Name() + `}`)
	ptx.Println(`
		func(` + receiverVariableName + ` *` + objectType.Name() + `) ` + string(errorHandlingMode) + `() * ` + newClassName + `{
		return & ` + newClassName + `{` + receiverVariableName + `:` + receiverVariableName + `}
	}`)

	for _, sourceMethodsTuple := range sourceMethodsTuples {
		sourceCode := sourceMethodsTuple.SourceCode
		for _, methodFunc := range sourceMethodsTuple.MethodList {
			methodName := methodFunc.Name.Name
			// Leave out the mode entrances a past run wrote (Must/Soft/Omit), so a wrapping does not get wrapped
			// Naming each mode sure states, and not the modes this run happens to want, counts when the two sets diverge
			// A run narrowed down to Must alone would otherwise treat a stale Omit as source and invoke a class it stopped generating
			// The scan leaves out this run's own artifact beforehand (utils.IsOutputFile), so this guard is what stands between a class and the artifacts of sibling runs sharing the source root
			// 把上一轮写下的模式入口（Must/Soft/Omit）排除掉，免得给包装再包一层
			// 这里点名的是 sure 声明的全部模式、而非本轮恰好要生成的那几个——两者不一致时才见分晓
			// 缩到只剩 Must 的那一轮，会把残留的 Omit 当成源方法，写出一句调用早已不再生成的类
			// 当前生成任务的产物已在扫描阶段排除（utils.IsOutputFile），因此这道守卫针对的是共用同一源目录的其他生成器留下的产物
			if slices.Contains(sure.ErrorHandlingModes(), sure.ErrorHandlingMode(methodName)) {
				continue
			}
			// ErrorHandlingMode is a plain string type, so calling code can state a mode of its own
			// Such a mode sits outside the set above, and its entrance belongs out of the wrapping just the same
			// ErrorHandlingMode 就是个字符串类型，调用方可以自定义模式
			// 那种模式不在上面那个集合里，但它的入口方法同样不该被包装
			if slices.Contains(options.ErrorHandlingModes, sure.ErrorHandlingMode(methodName)) {
				continue
			}

			// The method text refers to the exception handling package, so no input and no result can hide that name
			// 方法体要引用错误处理包，所以参数和返回值都不能遮住这个名字
			takenNames := map[string]bool{utils.RootName(handlerReference): true}

			params := syntaxgo_astnorm.GetSimpleArgElements(methodFunc.Type.Params.List, sourceCode)
			utils.SettleParamNames(params, takenNames)

			var results = make(syntaxgo_astnorm.NameTypeElements, 0)
			if methodFunc.Type.Results != nil {
				results = syntaxgo_astnorm.GetSimpleResElements(methodFunc.Type.Results.List, sourceCode)
			}

			// 返回值名避让已占用的名字：源方法 func (a *A) Get(res string) (int, error) 的匿名返回
			// 会被 GetSimpleResElements 命名为 res，与形参 res 撞车——具名返回处重复声明、方法体 := 左侧也撞。
			for _, result := range results {
				result.Name = utils.UniqueName(result.Name, takenNames)
				takenNames[result.Name] = true
			}

			var rightResultElements = make(syntaxgo_astnorm.NameTypeElements, 0)
			var errorResultElements = make(syntaxgo_astnorm.NameTypeElements, 0)
			for _, result := range results {
				if syntaxgo_astnode.GetText(sourceCode, result.Type) == "error" {
					errorResultElements = append(errorResultElements, result)
				} else {
					rightResultElements = append(rightResultElements, result)
				}
			}

			var errorHandlingStatements []string
			for _, errName := range errorResultElements.GenerateFunctionParams() {
				errorHandlingStatements = append(errorHandlingStatements, utils.FormatModeStatement(handlerReference, errorHandlingMode, errName))
			}

			// 包装方法的接收者名：避开字段名（否则生成 a.a）、参数名和返回值名（否则重复声明）。
			// 基名 "T"，冲突则加序号。
			takenNames[receiverVariableName] = true
			recvName := utils.UniqueName("T", takenNames)

			ptx.Println(`func (` + recvName + ` *` + newClassName + `) ` + methodName + `(` +
				params.FormatNamesWithKinds().MergeParts() +
				`)` + `(` +
				rightResultElements.FormatNamesWithKinds().MergeParts() +
				`) {`)

			methodInvocationStatement := recvName + `.` + receiverVariableName + `.` + methodName + `(` + params.GenerateFunctionParams().MergeParts() + `)`
			if len(results) > 0 {
				if len(rightResultElements) == len(results) {
					ptx.Println(results.GenerateFunctionParams().MergeParts() + "=" + methodInvocationStatement)
				} else {
					ptx.Println(results.GenerateFunctionParams().MergeParts() + ":=" + methodInvocationStatement)
				}
			} else {
				ptx.Println(methodInvocationStatement)
			}

			if len(errorHandlingStatements) > 0 {
				ptx.Println(strings.Join(errorHandlingStatements, "\n"))
			}

			if len(rightResultElements) > 0 {
				ptx.Println("return" + " " + rightResultElements.GenerateFunctionParams().MergeParts())
			}

			ptx.Println("}")
		}
	}
	return ptx.String()
}
