// Package utils holds the shared parts of the sure code generators
// Scans source files, carries imports across, names inputs, and writes files
//
// Package utils 存放 sure 各代码生成器共用的部分
// 扫描源文件、搬运导入声明、给参数取名、写出文件
package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"

	"github.com/yylego/done"
	"github.com/yylego/erero"
	"github.com/yylego/rese"
)

// MustRoot validates that path exists and is a DIR
// Panics when path does not exist, and when it is not a DIR
//
// MustRoot 验证路径存在且是目录
// 当路径不存在或不是目录时 panic
func MustRoot(root string) {
	if !rese.V1(os.Stat(root)).IsDir() {
		panic(erero.Errorf("%s is not a DIR", root))
	}
}

// MustFile validates that path exists and is a file
// Panics when path does not exist, and when it is a DIR
// Used to ensure target files exist before writing
//
// MustFile 验证路径存在且是文件
// 当路径不存在或是目录时 panic
// 用于在写入前确保目标文件存在
func MustFile(path string) {
	if rese.V1(os.Stat(path)).IsDir() {
		panic(erero.Errorf("%s is a DIR, not a file", path))
	}
}

// MustPlainTypeName returns the name of a type the codegens can wrap
// Panics on an unnamed type, and on a generic one such as Box[int], since the wrappings have no type parameters
//
// MustPlainTypeName 返回生成器能包装的类型的名字
// 遇到没有名字的类型会 panic，遇到 Box[int] 这样的泛型类型也会，因为生成的包装不带类型参数
func MustPlainTypeName(objectType reflect.Type) string {
	name := objectType.Name()
	if name == "" {
		panic(erero.Errorf("cannot wrap %s: the type has no name", objectType))
	}
	if strings.Contains(name, "[") {
		panic(erero.Errorf("cannot wrap %s: generic types are not supported", objectType))
	}
	return name
}

// MustWriteIntoPath creates parent paths and writes content to file
// Auto creates parent paths when needed
// Panics on error to ensure file operations succeed
//
// MustWriteIntoPath 创建父路径并将内容写入文件
// 需要时自动创建父路径
// 出错时 panic 以确保文件操作成功
func MustWriteIntoPath(path string, s string) {
	done.Done(os.MkdirAll(filepath.Dir(path), 0755))
	done.Done(os.WriteFile(path, []byte(s), 0644))
}

// GetGenPosFuncMark gets position information to trace code generation
// Returns formatted string showing source file and function that triggered generation
// Uses runtime.Caller to walk up the stack with the stated frame count
// Returns a blank string when position information cannot be determined
//
// GetGenPosFuncMark 获取调用位置信息，用于追踪代码生成
// 返回格式化字符串，显示触发生成的源文件和函数
// 使用 runtime.Caller 按指定帧数向上遍历调用栈
// 如果无法确定调用位置则返回空字符串
func GetGenPosFuncMark(skip int) string {
	// Get position info using runtime package
	// 使用 runtime 包获取调用位置信息
	pc, file, line, ok := runtime.Caller(skip + 1)
	if !ok {
		return ""
	}

	// Extract just the file name, not the whole path
	// 只提取文件名而不是完整路径
	filename := filepath.Base(file)

	fn := runtime.FuncForPC(pc)
	if fn == nil {
		return filename
	}

	// Extract just the function name, not the whole package path
	// 只提取函数名，不包含完整的包路径
	funcName := filepath.Base(fn.Name())
	return fmt.Sprintf("%s:%d -> %s", filename, line, funcName)
}
