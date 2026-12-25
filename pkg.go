package sure

import (
	"reflect"
	"strings"
)

// GetPkgPath returns the package path of the sure package
// Uses reflection to get the path from ErrorHandlingMode type
// Returns the absolute import path as a string
//
// GetPkgPath 返回 sure 包的包路径
// 使用反射从 ErrorHandlingMode 类型获取路径
// 返回绝对导入路径作为字符串
func GetPkgPath() string {
	return reflect.TypeFor[ErrorHandlingMode]().PkgPath()
}

// GetPkgName returns the package name of the sure package
// Reads it from the reflected type name (e.g. "sure.ErrorHandlingMode"), which
// stays correct even on versioned module paths whose trailing path segment is
// "v2" instead of the genuine package name
//
// GetPkgName 返回 sure 包的包名
// 从反射的类型名（形如 "sure.ErrorHandlingMode"）取包名段；
// 即便是 /vN 版本化模块（路径末段是 "v2" 而非真实包名）也依然正确
func GetPkgName() string {
	// 不用 syntaxgo_reflect.GetPkgNameV2，因为生成的代码在运行时引用这个根包，不为取一个包名多引入一个包
	typeName := reflect.TypeFor[ErrorHandlingMode]().String()
	if packageName, _, ok := strings.Cut(typeName, "."); ok {
		return packageName
	}
	return typeName
}
