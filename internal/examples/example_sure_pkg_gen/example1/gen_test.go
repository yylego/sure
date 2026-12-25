//go:build sure_generate || generate

package example1

import (
	"testing"

	"github.com/yylego/runpath"
	"github.com/yylego/sure"
	"github.com/yylego/sure/sure_pkg_gen"
	"github.com/yylego/syntaxgo/syntaxgo_reflect"
)

type ObjectType struct{}

// The tag keeps a plain go test ./... from rewriting the packages while concurrent tests compile them.
// The generated packages state no build constraint: sure_pkg_gen emits standalone packages that
// this package does not depend on, so a broken artifact cannot block regeneration
//
// 带上标签才会执行，普通的 go test ./... 不会在其他测试正编译这些包时改写它们。
// 生成的包不写构建约束：sure_pkg_gen 生成的是独立新包，当前包不依赖它，产物坏掉也挡不住重新生成
//
//go:generate go test -run ^TestGenerate$ -tags=sure_generate
func TestGenerate(t *testing.T) {
	pkgPath := syntaxgo_reflect.GetPkgPathV2[ObjectType]()
	sure_pkg_gen.GenerateSurePackage(runpath.PARENT.Path(), sure.SOFT, pkgPath)
	sure_pkg_gen.GenerateSurePackage(runpath.PARENT.Path(), sure.MUST, pkgPath)
	sure_pkg_gen.GenerateSurePackage(runpath.PARENT.Path(), sure.OMIT, pkgPath)
}
