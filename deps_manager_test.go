package main

import (
	"os"
	"path/filepath"
	"runtime"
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

// writeDepsFakePython 生成一个假的 python 可执行脚本，用标记文件模拟环境状态：
//
//	.has-pip      pip 可用（python -m pip --version 成功）
//	.ensurepip-ok ensurepip 可用（执行后补回 .has-pip）
//	.install-ok   pip install 成功；否则输出模拟的 wheel 缺失错误并以 1 退出
//
// pip install 的完整参数会记录到脚本旁的 .install-args，供断言 --user 行为。
func writeDepsFakePython(t *testing.T, dir string, markers ...string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "python3")
	content := `#!/bin/sh
dir="$(dirname "$0")"
if [ "$1" = "--version" ]; then
  echo "Python 3.12.1"
  exit 0
fi
if [ "$1" = "-m" ] && [ "$2" = "pip" ] && [ "$3" = "--version" ]; then
  if [ -f "$dir/.has-pip" ]; then
    echo "pip 23.0"
    exit 0
  fi
  echo "No module named pip" >&2
  exit 1
fi
if [ "$1" = "-m" ] && [ "$2" = "ensurepip" ]; then
  if [ -f "$dir/.ensurepip-ok" ]; then
    touch "$dir/.has-pip"
    exit 0
  fi
  echo "ensurepip is disabled" >&2
  exit 1
fi
if [ "$1" = "-m" ] && [ "$2" = "pip" ] && [ "$3" = "install" ]; then
  echo "$@" > "$dir/.install-args"
  if [ -f "$dir/.install-ok" ]; then
    echo "Successfully installed"
    exit 0
  fi
  echo "ERROR: Could not find a version that satisfies the requirement onnxruntime (from versions: none)" >&2
  exit 1
fi
if [ "$1" = "-c" ]; then
  echo "no"
  exit 0
fi
exit 0
`
	if err := os.WriteFile(p, []byte(content), 0755); err != nil {
		t.Fatal(err)
	}
	for _, m := range markers {
		if err := os.WriteFile(filepath.Join(dir, m), []byte{}, 0644); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

func readInstallArgs(t *testing.T, python string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(filepath.Dir(python), ".install-args"))
	if err != nil {
		t.Fatalf("读取 install 参数记录失败: %v", err)
	}
	return string(b)
}

// TestInstallPythonPackagesCapturesOutputTail 安装失败时错误信息应包含 pip 输出尾部，
// 而不是只有 exit status 1
func TestInstallPythonPackagesCapturesOutputTail(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("假 python 为 shell 脚本")
	}
	p := writeDepsFakePython(t, t.TempDir(), ".has-pip")
	err := InstallPythonPackages(p, []string{"onnxruntime"}, nil)
	if err == nil {
		t.Fatal("pip install 失败应返回错误")
	}
	msg := err.Error()
	if !strings.Contains(msg, "exit status 1") {
		t.Errorf("错误应包含原始退出状态，实际: %s", msg)
	}
	if !strings.Contains(msg, "Could not find a version") {
		t.Errorf("错误应附带 pip 输出尾部（真实失败原因），实际: %s", msg)
	}
}

// TestInstallPythonPackagesAddsUserFlagOutsideVenv 非 venv 环境安装应加 --user，
// 避免对 root 所有的 site-packages 目录的权限问题
func TestInstallPythonPackagesAddsUserFlagOutsideVenv(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("假 python 为 shell 脚本")
	}
	p := writeDepsFakePython(t, t.TempDir(), ".has-pip", ".install-ok")
	if err := InstallPythonPackages(p, []string{"numpy"}, nil); err != nil {
		t.Fatalf("安装应成功: %v", err)
	}
	if args := readInstallArgs(t, p); !strings.Contains(args, "--user") {
		t.Errorf("非 venv 环境应加 --user，实际参数: %s", args)
	}
}

// TestInstallPythonPackagesNoUserFlagInVenv venv 内 pip 会拒绝 --user，不应添加
func TestInstallPythonPackagesNoUserFlagInVenv(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("假 python 为 shell 脚本")
	}
	venv := t.TempDir()
	p := writeDepsFakePython(t, filepath.Join(venv, "bin"), ".has-pip", ".install-ok")
	// 标准 venv 布局：<venv>/pyvenv.cfg
	if err := os.WriteFile(filepath.Join(venv, "pyvenv.cfg"), []byte("home = /usr/bin\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := InstallPythonPackages(p, []string{"numpy"}, nil); err != nil {
		t.Fatalf("安装应成功: %v", err)
	}
	if args := readInstallArgs(t, p); strings.Contains(args, "--user") {
		t.Errorf("venv 内不应加 --user，实际参数: %s", args)
	}
}

// TestEnsurePipRepairsMissingPip 缺 pip 时先尝试 ensurepip 自动修复再安装
func TestEnsurePipRepairsMissingPip(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("假 python 为 shell 脚本")
	}
	p := writeDepsFakePython(t, t.TempDir(), ".ensurepip-ok", ".install-ok")
	if err := InstallPythonPackages(p, []string{"numpy"}, nil); err != nil {
		t.Fatalf("ensurepip 修复后安装应成功: %v", err)
	}
	if args := readInstallArgs(t, p); !strings.Contains(args, "install") {
		t.Errorf("ensurepip 修复后应继续执行 pip install，实际参数: %s", args)
	}
}

// TestEnsurePipFailureGivesActionableError 缺 pip 且 ensurepip 失败时，
// 错误信息应明确指出缺 pip 并给出手动修复方法
func TestEnsurePipFailureGivesActionableError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("假 python 为 shell 脚本")
	}
	p := writeDepsFakePython(t, t.TempDir())
	err := InstallPythonPackages(p, []string{"numpy"}, nil)
	if err == nil {
		t.Fatal("缺 pip 且 ensurepip 失败应返回错误")
	}
	msg := err.Error()
	if !strings.Contains(msg, "pip") || !strings.Contains(msg, "ensurepip") {
		t.Errorf("错误应说明缺 pip 并给出 ensurepip 指引，实际: %s", msg)
	}
}

// TestPythonInVenvDetection pyvenv.cfg 存在时判定为 venv，否则通过解释器自报判定
func TestPythonInVenvDetection(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("假 python 为 shell 脚本")
	}
	venv := t.TempDir()
	p := writeDepsFakePython(t, filepath.Join(venv, "bin"))
	if pythonInVenv(p) {
		t.Error("无 pyvenv.cfg 且解释器自报 no 时不应判定为 venv")
	}
	if err := os.WriteFile(filepath.Join(venv, "pyvenv.cfg"), []byte("home = /usr/bin\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if !pythonInVenv(p) {
		t.Error("pyvenv.cfg 存在时应判定为 venv")
	}
}
