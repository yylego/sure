package example2_test

import (
	"encoding/json"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/sure/internal/examples/example_sure_pkg_gen/example2/example2_must"
	"github.com/yylego/sure/internal/examples/example_sure_pkg_gen/example2/example2_soft"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

type article struct {
	Title string `json:"title"`
}

// TestLogSite checks the log written through a generated wrapping points at the code that invokes the wrapping
// TestLogSite 检查经过生成的包装函数写出的日志，指向调用包装函数的代码
func TestLogSite(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	saved := zaplog.LOGS
	zaplog.LOGS = zaplog.NewSkipLogs(zap.New(core, zap.AddCaller()))
	t.Cleanup(func() { zaplog.LOGS = saved })
	_, path, _, ok := runtime.Caller(0)
	require.True(t, ok)

	example2_soft.Bind[article]([]byte("{"))
	require.Panics(t, func() { example2_must.Bind[article]([]byte("{")) })

	entries := logs.TakeAll()
	require.Len(t, entries, 2)
	require.Equal(t, zapcore.WarnLevel, entries[0].Level)
	require.Equal(t, zapcore.PanicLevel, entries[1].Level)
	for _, item := range entries {
		require.Equal(t, path, item.Caller.File)
	}
}

// TestPanicCause checks the generated Must wrapping panics with the error itself
// TestPanicCause 检查生成的 Must 包装函数用这个错误本身 panic
func TestPanicCause(t *testing.T) {
	defer func() {
		cause, ok := recover().(error)
		require.True(t, ok)
		var syntaxCause *json.SyntaxError
		require.ErrorAs(t, cause, &syntaxCause)
	}()
	example2_must.Bind[article]([]byte("{"))
}
