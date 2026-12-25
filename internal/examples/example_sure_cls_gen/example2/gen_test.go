//go:build sure_generate || generate

package example2

import (
	"testing"

	"github.com/yylego/runpath"
	"github.com/yylego/runpath/runtestpath"
	"github.com/yylego/sure/sure_cls_gen"
	"github.com/yylego/syntaxgo"
	"github.com/yylego/syntaxgo/syntaxgo_ast"
)

//go:generate go test -run ^TestGenerate$ -tags=sure_generate
func TestGenerate(t *testing.T) {
	cfg := &sure_cls_gen.ClassGenConfig{
		ClassGenOptions: sure_cls_gen.NewClassGenOptions(runpath.PARENT.Path()).
			WithHandlerFuncReference("done"),
		PackageName: syntaxgo.CurrentPackageName(),
		ImportOptions: syntaxgo_ast.NewPackageImportOptions().
			AddPkgPath("github.com/yylego/done"),
		OutputPath: runtestpath.SrcPath(t),
	}

	sure_cls_gen.GenerateClasses(cfg, Example{}, Demo{})
}
