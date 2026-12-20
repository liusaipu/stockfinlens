package analyzer

import (
	"strings"
	"testing"
)

// TestWriteModule8MissingDepsHint 缺依赖错误应引导用户使用应用内一键安装
func TestWriteModule8MissingDepsHint(t *testing.T) {
	var b strings.Builder
	ml := &MLPredictionData{
		MLError: "缺少 Python 依赖包: onnxruntime。请在终端运行: pip3 install onnxruntime",
	}
	writeModule8(&b, nil, "", "", ml)
	out := b.String()
	if !strings.Contains(out, "检测运行环境") || !strings.Contains(out, "一键安装") {
		t.Errorf("缺依赖提示应指向应用内一键安装入口，实际:\n%s", out)
	}
	// 手动 pip 方案保留为备选
	if !strings.Contains(out, "pip3 install") {
		t.Errorf("应保留手动 pip 安装方案，实际:\n%s", out)
	}
}

// TestWriteModule8StoreShimHint Windows Store shim 错误应给出卸载重装指引
func TestWriteModule8StoreShimHint(t *testing.T) {
	var b strings.Builder
	ml := &MLPredictionData{
		MLError: `检测到 Windows Store 版 Python（C:\Users\foo\AppData\Local\Microsoft\WindowsApps\python.exe），无法运行 ML 推理（exit status 9009）`,
	}
	writeModule8(&b, nil, "", "", ml)
	out := b.String()
	if !strings.Contains(out, "Windows Store") || !strings.Contains(out, "python.org") {
		t.Errorf("Store shim 提示应包含 Windows Store 说明与 python.org 指引，实际:\n%s", out)
	}
}

// TestWriteModule8NoErrorGenericHint 无明确错误时保留通用排查建议
func TestWriteModule8NoErrorGenericHint(t *testing.T) {
	var b strings.Builder
	writeModule8(&b, nil, "", "", nil)
	out := b.String()
	if !strings.Contains(out, "检测运行环境") && !strings.Contains(out, "检测 Python 环境") {
		t.Errorf("应给出运行环境检测入口提示，实际:\n%s", out)
	}
}
