package utils

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestMustWriteIntoPath checks missing parent paths get created and the content lands in the file
// TestMustWriteIntoPath 检查缺少的父目录会被创建，内容写进文件
func TestMustWriteIntoPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "demo", "one.txt")
	MustWriteIntoPath(path, "content")
	MustFile(path)
	MustRoot(filepath.Dir(path))

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "content", string(data))
}
