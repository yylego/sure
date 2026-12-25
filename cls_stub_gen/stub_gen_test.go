package cls_stub_gen

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/rese"
	"github.com/yylego/sure"
	"github.com/yylego/sure/internal/utils"
)

// A gives the signature checks a type name to look up
// Its methods live in the scanned source beneath instead of here, since the codegen reads signatures out of files on disk
//
// A 给"方法签名"用例一个可查的类型名
// 它的方法在下面那份被扫描的源码里、而不在这儿，因为生成器是从磁盘上的文件里读签名的
type A struct{}

// TestGenerateStubCode checks each exported method becomes a package-scope function, with source-package types gaining the package prefix
// Methods the target package cannot invoke, and signatures it cannot write, get left out
//
// TestGenerateStubCode 检查每个导出方法都变成包级函数，源包自己的类型带上包前缀
// 目标包调用不到的方法、写不出的签名都会跳过
func TestGenerateStubCode(t *testing.T) {
	sourceRoot := t.TempDir()
	src := `package cls_stub_gen

type A struct{}

type Param struct{}

type box struct{}

func (a *A) Get() *A { return a }

func (a *A) Set(string) error { return nil }

func (a *A) Sub(x, y int) (int, error) { return x - y, nil }

func (a *A) How(params ...*Param) {}

func (a *A) List(items []Param) ([]Param, error) { return items, nil }

func (a *A) hidden(x int) error { return nil }

func (a *A) Open() (*box, error) { return nil, nil }
`
	require.NoError(t, os.WriteFile(filepath.Join(sourceRoot, "source.go"), []byte(src), 0o644))

	code := generateStubCode(NewStubParam(A{}, "cls_stub_gen.ONE"), utils.CollectReceiverMethods(sourceRoot, "A", ""), "cls_stub_gen")
	t.Log("\n" + code)

	require.Contains(t, code, "func Get()(*cls_stub_gen.A)")
	require.Contains(t, code, "func Set(arg string)(error)")
	require.Contains(t, code, "func Sub(x int, y int)")
	require.Contains(t, code, "func How(params ...*cls_stub_gen.Param)")
	require.Contains(t, code, "cls_stub_gen.ONE.How(params...)")
	require.Contains(t, code, "func List(items []cls_stub_gen.Param)([]cls_stub_gen.Param,error)")
	require.NotContains(t, code, "hidden")
	require.NotContains(t, code, "Open")
}

// BlankBox gives the blank-input check a type name to look up
// BlankBox 给"空白参数"用例一个可查的类型名
type BlankBox struct{}

// TestGenerateStubParamNames guards the input names in a stub
// A blank "_" gets a name, since the stub passes each input on and `X.F(_)` cannot compile
// One named the same as the package gets a new name, since the stub reaches the instance through that package
//
// TestGenerateStubParamNames 守护存根里的参数名
// 叫 "_" 的参数会有名字，因为存根要把每个参数传下去，而 `X.F(_)` 编译不过
// 与包同名的参数会另起名字，因为存根要通过这个包找到实例
func TestGenerateStubParamNames(t *testing.T) {
	sourceRoot := t.TempDir()
	src := `package cls_stub_gen

type BlankBox struct{}

func (b *BlankBox) Take(_ int, s string) error { return nil }

func (b *BlankBox) Load(cls_stub_gen string) error { return nil }
`
	require.NoError(t, os.WriteFile(filepath.Join(sourceRoot, "tempsource.go"), []byte(src), 0644))

	code := generateStubCode(NewStubParam(BlankBox{}, "cls_stub_gen.BOX"), utils.CollectReceiverMethods(sourceRoot, "BlankBox", ""), "cls_stub_gen")
	t.Log("\n" + code)

	require.Contains(t, code, "func Take(arg int, s string)")
	require.Contains(t, code, "cls_stub_gen.BOX.Take(arg, s)")
	require.Contains(t, code, "func Load(cls_stub_gen0 string)")
	require.Contains(t, code, "cls_stub_gen.BOX.Load(cls_stub_gen0)")
}

// TestGenerateStubsWithSameNameImport checks the package gains an alias when the source imports one with the same name, and the namespace follows it
// TestGenerateStubsWithSameNameImport 检查源文件引用了同名的包时，源包会带别名，命名空间也跟着换
func TestGenerateStubsWithSameNameImport(t *testing.T) {
	sourceRoot := t.TempDir()
	src := `package cls_stub_gen

import cls_stub_gen "encoding/json"

type BlankBox struct{}

func (b *BlankBox) Scan(dec *cls_stub_gen.Decoder) (*BlankBox, error) { return b, nil }
`
	require.NoError(t, os.WriteFile(filepath.Join(sourceRoot, "tempsource.go"), []byte(src), 0o644))

	outputPath := filepath.Join(t.TempDir(), "gen.go")
	cfg := NewStubGenConfig(sourceRoot, "tempstub", outputPath).WithAllowFileCreation(true)
	GenerateStubs(cfg, NewStubParam(BlankBox{}, "cls_stub_gen.BOX"))

	code := string(rese.V1(os.ReadFile(outputPath)))
	t.Log("\n" + code)

	require.Contains(t, code, "\tcls_stub_gen0 \"github.com/yylego/sure/cls_stub_gen\"\n")
	require.Contains(t, code, "func Scan(dec *cls_stub_gen.Decoder) (*cls_stub_gen0.BlankBox, error) {")
	require.Contains(t, code, "return cls_stub_gen0.BOX.Scan(dec)")
}

// Gizmo hands the codegen a type name to look up
// Its methods live in the scanned source below instead of here
//
// Gizmo 给生成器一个可查的类型名
// 它的方法在下面那份被扫描的源码里、而不在这儿
type Gizmo struct{}

// scannedSource is written into a temp path and scanned from there
//
// Both imports resist guessing: timekit is an alias, and the yaml package sits at a
// path ending in .v3, so the import block of this source is the one place to get
// them. Amount belongs to the scanned package, and the stubs land in a distinct
// package, so it has to gain the package prefix.
//
// The package clause states cls_stub_gen so it matches the package holding Gizmo,
// which is where the prefix comes from, keeping the fixture true to how it gets used.
//
// scannedSource 写进临时目录、并从那里被扫描的源码
//
// timekit 与 yaml 都猜不出来：timekit 是别名，yaml 的路径以 .v3 结尾，
// 只有这份源码的导入块里写着它们。Amount 则属于被扫描的那个包，
// 而存根落在另一个包里，所以它必须被加上包前缀。
//
// package 子句写 cls_stub_gen，与 Gizmo 所在的包一致——前缀正是从那儿来的，
// 这样用例才与真实用法对得上。
const scannedSource = `package cls_stub_gen

import (
	timekit "time"
	"gopkg.in/yaml.v3"
)

type Amount struct {
	Code int
}

type Gizmo struct{}

func (g *Gizmo) Convert(span timekit.Duration, amount Amount) (yaml.Node, error) {
	return yaml.Node{}, nil
}
`

// TestGenerateStubsCarriesSourceImports checks the scanned import block reaches the output
// Checks that a qualified type gains no second package prefix
//
// That second half is the point here: the stub codegen prefixes types belonging to
// the scanned package, and mistaking timekit.Duration as one of those would emit
// cls_stub_gen.timekit.Duration, which cannot compile.
//
// TestGenerateStubsCarriesSourceImports 检查被扫描文件的导入块会进入生成代码
// 检查已限定的类型不会被再加一层包前缀
//
// 后半句是这里的重点：存根生成器会给属于被扫描包的类型加前缀，
// 若它把 timekit.Duration 也当成那一类，就会写出 cls_stub_gen.timekit.Duration，编译不过。
func TestGenerateStubsCarriesSourceImports(t *testing.T) {
	sourceRoot := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(sourceRoot, "tempsource.go"), []byte(scannedSource), 0644))

	outputPath := filepath.Join(t.TempDir(), "gen.go")
	cfg := NewStubGenConfig(sourceRoot, "tempstub", outputPath).WithAllowFileCreation(true)
	GenerateStubs(cfg, NewStubParam(Gizmo{}, "cls_stub_gen.GIZMO"))

	generatedCode := string(rese.V1(os.ReadFile(outputPath)))
	t.Log("\n" + generatedCode)

	// The alias and the versioned path both have to move across
	// 别名与版本化路径都得跟着过来
	require.Contains(t, generatedCode, `timekit "time"`)
	require.Contains(t, generatedCode, `"gopkg.in/yaml.v3"`)
	// A type of the scanned package gains the package prefix
	// 被扫描包自己的类型要加包前缀
	require.Contains(t, generatedCode, "cls_stub_gen.Amount")
	// An outside type that came in qualified gains no second prefix
	// 已限定的外部类型不能被再加一层前缀
	require.NotContains(t, generatedCode, "cls_stub_gen.timekit.")
	require.NotContains(t, generatedCode, "cls_stub_gen.yaml.")
	// The escape hatch that keeps a broken artifact from locking its own package
	// 那道让破损产物无法卡住自身所在包的退路
	require.Contains(t, generatedCode, "//go:build "+sure.DirectiveSkipGenerate)
}

// generateGizmoStubs runs the stub codegen off the config at hand and hands the output back
// The scanned source is the fixture shared with the import checks, so these checks remain about the build constraint alone
//
// generateGizmoStubs 用手头这份配置跑一趟存根生成，并把产物内容返回
// 被扫描的源码沿用导入检查那份共享用例，好让这里的检查只关乎构建约束
func generateGizmoStubs(t *testing.T, settleConfig func(cfg *StubGenConfig)) string {
	t.Helper()
	sourceRoot := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(sourceRoot, "tempsource.go"), []byte(scannedSource), 0644))

	outputPath := filepath.Join(t.TempDir(), "gen.go")
	cfg := &StubGenConfig{
		SourceRootPath:    sourceRoot,
		TargetPackageName: "tempstub",
		OutputPath:        outputPath,
		AllowFileCreation: true,
	}
	settleConfig(cfg)
	GenerateStubs(cfg, NewStubParam(Gizmo{}, "cls_stub_gen.GIZMO"))

	return string(rese.V1(os.ReadFile(outputPath)))
}

// TestGenerateStubsGivesABareConfigTheBuildConstraint checks a config built as a plain struct value gets the escape hatch just the same
//
// # Both shapes are open to callers, the struct value and NewStubGenConfig, so both have to give the same default
//
// TestGenerateStubsGivesABareConfigTheBuildConstraint 检查直接写结构体字面量的配置照样拿得到那道退路。
//
// 结构体字面量和 NewStubGenConfig 两种写法调用方都能用，所以默认值必须一样
func TestGenerateStubsGivesABareConfigTheBuildConstraint(t *testing.T) {
	generatedCode := generateGizmoStubs(t, func(cfg *StubGenConfig) {})
	t.Log("\n" + generatedCode)

	require.Contains(t, generatedCode, "//go:build "+sure.DirectiveSkipGenerate)
}

// TestGenerateStubsKeepsAStatedDirective checks a directive stated on the struct beats the fallback
// TestGenerateStubsKeepsAStatedDirective 检查在结构体上写明的指令优先于兜底值
func TestGenerateStubsKeepsAStatedDirective(t *testing.T) {
	generatedCode := generateGizmoStubs(t, func(cfg *StubGenConfig) {
		cfg.GoBuildDirective = "!tempstub_generate"
	})
	t.Log("\n" + generatedCode)

	require.Contains(t, generatedCode, "//go:build !tempstub_generate")
	require.NotContains(t, generatedCode, "//go:build "+sure.DirectiveSkipGenerate)
}

// TestGenerateStubsHonourADeliberateBlank checks WithNoBuildDirective reaches a blank constraint
//
// Blank means two things callers can intend, and this is the one that has to survive the fallback.
//
// TestGenerateStubsHonourADeliberateBlank 检查 WithNoBuildDirective 确实能得到"不写约束"
//
// 空串承载着调用方的两种意图，而这一种必须能扛过兜底值。
func TestGenerateStubsHonourADeliberateBlank(t *testing.T) {
	generatedCode := generateGizmoStubs(t, func(cfg *StubGenConfig) {
		cfg.WithNoBuildDirective()
	})
	t.Log("\n" + generatedCode)

	require.NotContains(t, generatedCode, "//go:build")
}
