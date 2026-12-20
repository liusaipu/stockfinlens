package main

import (
	"strings"
	"testing"
)

// TestParsePythonVersion 验证 `python --version` 输出的解析
func TestParsePythonVersion(t *testing.T) {
	cases := []struct {
		in    string
		major int
		minor int
		ok    bool
	}{
		{"Python 3.12.1", 3, 12, true},
		{"Python 3.9.18", 3, 9, true},
		{"Python 3.10.0", 3, 10, true},
		{"Python 4.0.0", 4, 0, true},
		{"Python 3.11", 3, 11, true},
		{"Python", 0, 0, false},
		{"", 0, 0, false},
		{"not a version", 0, 0, false},
	}
	for _, c := range cases {
		major, minor, ok := parsePythonVersion(c.in)
		if major != c.major || minor != c.minor || ok != c.ok {
			t.Errorf("parsePythonVersion(%q) = (%d, %d, %v)，期望 (%d, %d, %v)",
				c.in, major, minor, ok, c.major, c.minor, c.ok)
		}
	}
}

// TestPythonVersionMeets 验证最低版本（3.10+）判断
func TestPythonVersionMeets(t *testing.T) {
	cases := []struct {
		in   string
		meet bool
	}{
		{"Python 3.12.1", true},
		{"Python 3.10.0", true},
		{"Python 3.9.18", false},
		{"Python 2.7.18", false},
		{"Python 4.0.0", true},
		// 无法解析时不误报
		{"", true},
		{"garbage", true},
	}
	for _, c := range cases {
		if got := pythonVersionMeets(c.in, minPythonMajor, minPythonMinor); got != c.meet {
			t.Errorf("pythonVersionMeets(%q) = %v，期望 %v", c.in, got, c.meet)
		}
	}
}

// TestPathIsWindowsStoreShim 验证 Windows Store shim 路径识别
func TestPathIsWindowsStoreShim(t *testing.T) {
	cases := []struct {
		path   string
		isShim bool
	}{
		{`C:\Users\foo\AppData\Local\Microsoft\WindowsApps\python.exe`, true},
		{`C:\Users\foo\AppData\Local\Microsoft\WindowsApps\PythonSoftwareFoundation.Python.3.12_qbz5n2kfra8p0\python.exe`, true},
		{"C:/Users/foo/AppData/Local/Microsoft/WindowsApps/python.exe", true},
		{`C:\Python312\python.exe`, false},
		{`C:\Program Files\Python312\python.exe`, false},
		{"/usr/bin/python3", false},
		{"/opt/homebrew/bin/python3", false},
		{"", false},
	}
	for _, c := range cases {
		if got := pathIsWindowsStoreShim(c.path); got != c.isShim {
			t.Errorf("pathIsWindowsStoreShim(%q) = %v，期望 %v", c.path, got, c.isShim)
		}
	}
}

// TestInstallPythonPackagesRejectsStoreShim Store shim 应直接报错而非触发 exit status 9009
func TestInstallPythonPackagesRejectsStoreShim(t *testing.T) {
	shimPath := `C:\Users\foo\AppData\Local\Microsoft\WindowsApps\python.exe`
	err := InstallPythonPackages(shimPath, []string{"numpy"}, nil)
	if err == nil {
		t.Fatal("Store shim 路径应返回错误")
	}
	msg := err.Error()
	if !strings.Contains(msg, "Windows Store") || !strings.Contains(msg, "9009") {
		t.Errorf("错误信息应明确说明 Windows Store 与 9009 原因，实际: %s", msg)
	}
	if !strings.Contains(msg, "python.org") {
		t.Errorf("错误信息应给出 python.org 安装指引，实际: %s", msg)
	}
}

// TestDepsCheckedMarker 验证首次检测标记的写入与过期判断
func TestDepsCheckedMarker(t *testing.T) {
	// 隔离用户真实 HOME，标记文件落在临时目录
	t.Setenv("HOME", t.TempDir())

	if hasCheckedDeps() {
		t.Fatal("未写入标记时不应视为已检测")
	}
	if err := markDepsChecked(); err != nil {
		t.Fatalf("写入标记失败: %v", err)
	}
	if !hasCheckedDeps() {
		t.Fatal("写入标记后应视为已检测")
	}
}
