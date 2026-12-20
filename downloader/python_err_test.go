package downloader

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"testing"
)

// TestWrapPythonExecErrNotFound 未安装 Python 时应给出安装指引而非原始 exec 错误
func TestWrapPythonExecErrNotFound(t *testing.T) {
	err := wrapPythonExecErr("政策库更新脚本执行", fmt.Errorf("exec: %w", exec.ErrNotFound))
	if err == nil {
		t.Fatal("应返回错误")
	}
	msg := err.Error()
	if !strings.Contains(msg, "未检测到 Python") {
		t.Errorf("错误信息应提示未检测到 Python，实际: %s", msg)
	}
	if !strings.Contains(msg, "政策库更新脚本执行") {
		t.Errorf("错误信息应包含功能上下文，实际: %s", msg)
	}
}

// TestWrapPythonExecErrNil nil 输入应返回 nil
func TestWrapPythonExecErrNil(t *testing.T) {
	if err := wrapPythonExecErr("测试", nil); err != nil {
		t.Errorf("nil 输入应返回 nil，实际: %v", err)
	}
}

// TestWrapPythonExecErrGeneric 其他错误应保留原始信息并附上下文
func TestWrapPythonExecErrGeneric(t *testing.T) {
	orig := errors.New("permission denied")
	err := wrapPythonExecErr("行业数据库更新脚本执行", orig)
	if err == nil {
		t.Fatal("应返回错误")
	}
	if !strings.Contains(err.Error(), "permission denied") || !strings.Contains(err.Error(), "行业数据库更新脚本执行") {
		t.Errorf("错误信息应包含原始错误与上下文，实际: %s", err.Error())
	}
}
