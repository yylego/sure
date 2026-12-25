package utils

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestSettleNames checks blank names get one based on position, and names in use gain a suffix
// TestSettleNames 检查空白名按位置取名，已被占用的名字加上序号
func TestSettleNames(t *testing.T) {
	takenNames := map[string]bool{"demo": true}
	names := SettleNames([]string{"a", "_", "demo", ""}, takenNames)
	require.Equal(t, []string{"a", "arg1", "demo0", "arg3"}, names)
	require.Equal(t, map[string]bool{"demo": true, "a": true, "arg1": true, "demo0": true, "arg3": true}, takenNames)
}

// TestRootName checks the leading segment of a reference comes back
// TestRootName 检查返回引用的头一段
func TestRootName(t *testing.T) {
	require.Equal(t, "done", RootName("done"))
	require.Equal(t, "example", RootName("example.NODE"))
}

// TestListSourceFiles checks the list holds the source files of the present build, leaving out tests, the output file and files that belong to a distinct platform
// TestListSourceFiles 检查只列出当前构建会用到的源文件，测试文件、产物文件和别的平台的文件都不列
func TestListSourceFiles(t *testing.T) {
	root := t.TempDir()
	content := []byte("package demo\n")
	outputPath := filepath.Join(root, "sure.gen.go")
	require.NoError(t, os.WriteFile(filepath.Join(root, "demo.go"), content, 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "demo_test.go"), content, 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "demo_plan9.go"), content, 0o644))
	require.NoError(t, os.WriteFile(outputPath, content, 0o644))

	require.Equal(t, []string{filepath.Join(root, "demo.go")}, ListSourceFiles(root, outputPath))
}
