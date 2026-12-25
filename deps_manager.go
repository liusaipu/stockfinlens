package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/liusaipu/stockfinlens/pyexec"

	"time"
)

// PythonPackage 需要检测/安装的 Python 包
type PythonPackage struct {
	Name       string `json:"name"`       // pip 安装名
	ModuleName string `json:"moduleName"` // Python import 名
	Display    string `json:"display"`    // 显示名称
	Required   bool   `json:"required"`   // 是否为核心必需包
	Installed  bool   `json:"installed"`  // 是否已安装
	Version    string `json:"version"`    // 已安装版本号
}

// PythonEnvResult Python 环境检测结果
type PythonEnvResult struct {
	PythonFound      bool            `json:"pythonFound"`
	PythonPath       string          `json:"pythonPath"`
	Version          string          `json:"version"`
	Runnable         bool            `json:"runnable"`         // Python 可正常执行（--version 有输出）
	IsStorePython    bool            `json:"isStorePython"`    // Windows Store shim（无法运行 pip，会导致 exit status 9009）
	MeetsRequirement bool            `json:"meetsRequirement"` // 版本 >= 3.10
	MinPythonVersion string          `json:"minPythonVersion"` // 最低要求版本，如 "3.10"
	Packages         []PythonPackage `json:"packages"`
	AllReady         bool            `json:"allReady"` // 所有必需包都已安装
	Ready            bool            `json:"ready"`    // 所有包（含可选）都已安装
	Missing          []string        `json:"missing"`  // 缺失的包名列表
	// FoundPythons 系统中探测到的全部解释器（含版本），用于版本不满足时引导用户
	FoundPythons []string `json:"foundPythons"`
}

// minPythonMajor/minPythonMinor 本应用要求的最低 Python 版本（唯一来源在 pyexec 包）
const (
	minPythonMajor = pyexec.MinMajor
	minPythonMinor = pyexec.MinMinor
)

// requiredPackages 定义需要检测的核心包列表
var requiredPackages = []PythonPackage{
	{Name: "onnxruntime", ModuleName: "onnxruntime", Display: "ONNX Runtime", Required: true},
	{Name: "scikit-learn", ModuleName: "sklearn", Display: "scikit-learn", Required: true},
	{Name: "numpy", ModuleName: "numpy", Display: "NumPy", Required: true},
	{Name: "pandas", ModuleName: "pandas", Display: "Pandas", Required: true},
	{Name: "akshare", ModuleName: "akshare", Display: "akshare", Required: true},
	{Name: "requests", ModuleName: "requests", Display: "Requests", Required: false},
	{Name: "openpyxl", ModuleName: "openpyxl", Display: "openpyxl", Required: false},
}

// findPythonExecutable 查找系统中最合适的 Python 可执行文件。
// 发现逻辑集中在 pyexec 包（项目 .venv → 常见安装位置 → 登录 shell PATH → 当前 PATH，
// 按版本号筛选 >= 3.10），保证 GUI（PATH 极简）与终端下行为一致，
// 且环境检测与实际运行使用同一解释器。
func findPythonExecutable() string {
	return pyexec.Find(minPythonMajor, minPythonMinor)
}

// pathIsWindowsStoreShim 判断路径是否指向 Windows Store 版 Python 的 redirector/shim
func pathIsWindowsStoreShim(p string) bool {
	return pyexec.IsWindowsStoreShim(p)
}

// isWindowsStorePython 仅在 Windows 上判断是否为 Store 版 shim
func isWindowsStorePython(p string) bool {
	if runtime.GOOS != "windows" {
		return false
	}
	return pathIsWindowsStoreShim(p)
}

// parsePythonVersion 解析 `python --version` 输出（形如 "Python 3.12.1"）的主次版本号
func parsePythonVersion(versionOutput string) (major, minor int, ok bool) {
	return pyexec.ParseVersion(versionOutput)
}

// pythonVersionMeets 判断版本输出是否满足最低要求
func pythonVersionMeets(versionOutput string, minMajor, minMinor int) bool {
	return pyexec.VersionMeets(versionOutput, minMajor, minMinor)
}

// checkPythonPackage 检测单个 Python 包是否已安装
func checkPythonPackage(python, moduleName string) (bool, string) {
	script := fmt.Sprintf(
		"import sys, importlib; "+
			"m = importlib.import_module('%s'); "+
			"print(getattr(m, '__version__', getattr(m, 'VERSION', 'unknown'))); "+
			"sys.exit(0)",
		moduleName,
	)
	out, err := exec.Command(python, "-c", script).Output()
	if err != nil {
		return false, ""
	}
	return true, strings.TrimSpace(string(out))
}

// CheckPythonEnv 检测 Python 环境及依赖包状态
func CheckPythonEnv() *PythonEnvResult {
	result := &PythonEnvResult{
		Packages:         make([]PythonPackage, len(requiredPackages)),
		Missing:          []string{},
		FoundPythons:     []string{},
		MinPythonVersion: fmt.Sprintf("%d.%d", minPythonMajor, minPythonMinor),
	}
	copy(result.Packages, requiredPackages)

	interpreters := pyexec.Discover(minPythonMajor, minPythonMinor)
	for _, it := range interpreters {
		desc := it.Path
		if it.Version != "" {
			desc += "（" + it.Version + "）"
		}
		result.FoundPythons = append(result.FoundPythons, desc)
	}
	if len(interpreters) == 0 {
		return result
	}
	chosen := interpreters[0]
	python := chosen.Path
	result.PythonFound = true
	result.PythonPath = python
	result.IsStorePython = isWindowsStorePython(python)
	result.Version = chosen.Version
	result.Runnable = result.Version != ""
	result.MeetsRequirement = result.Runnable && pythonVersionMeets(result.Version, minPythonMajor, minPythonMinor)

	// Store shim 或无法执行的 Python 无法可靠运行 pip / 检测包，
	// 直接列出必需包清单，由前端引导用户先修复 Python 本体
	if result.IsStorePython || !result.Runnable {
		for _, pkg := range result.Packages {
			if pkg.Required {
				result.Missing = append(result.Missing, pkg.Name)
			}
		}
		return result
	}

	allReady := true
	ready := true
	for i := range result.Packages {
		pkg := &result.Packages[i]
		installed, version := checkPythonPackage(python, pkg.ModuleName)
		pkg.Installed = installed
		pkg.Version = version
		if !installed {
			result.Missing = append(result.Missing, pkg.Name)
			ready = false
			if pkg.Required {
				allReady = false
			}
		}
	}
	// 版本低于 3.10 时即使包已安装也认为环境未就绪（onnxruntime 等要求 3.10+）
	result.AllReady = allReady && result.MeetsRequirement
	result.Ready = ready && result.MeetsRequirement
	return result
}

// InstallPythonPackages 安装指定的 Python 包，返回实时输出
func InstallPythonPackages(python string, packages []string, onOutput func(string)) error {
	// Windows Store shim 无法运行 pip（会触发 exit status 9009），直接给出可操作的指引。
	// WindowsApps 路径本身即足以判定，无需依赖 GOOS（也便于测试）。
	if pathIsWindowsStoreShim(python) {
		return fmt.Errorf("检测到 Windows Store 版 Python（%s），它不支持命令行 pip 安装（会导致 exit status 9009）。请卸载后从 https://www.python.org/downloads/ 安装 Python %d.%d+ 并勾选 \"Add Python to PATH\"，重启本应用后重试", python, minPythonMajor, minPythonMinor)
	}
	args := append([]string{"-m", "pip", "install"}, packages...)
	cmd := exec.Command(python, args...)
	cmd.Env = append(os.Environ(), "PYTHONIOENCODING=utf-8")

	setHideWindow(cmd)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}

	if err := cmd.Start(); err != nil {
		return err
	}

	go func() {
		buf := make([]byte, 1024)
		for {
			n, err := stdout.Read(buf)
			if n > 0 && onOutput != nil {
				onOutput(string(buf[:n]))
			}
			if err != nil {
				break
			}
		}
	}()
	go func() {
		buf := make([]byte, 1024)
		for {
			n, err := stderr.Read(buf)
			if n > 0 && onOutput != nil {
				onOutput(string(buf[:n]))
			}
			if err != nil {
				break
			}
		}
	}()

	return cmd.Wait()
}

// depsMarkerPath 依赖检查标记文件路径
func depsMarkerPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "stock-analyzer", "deps_checked")
}

// hasCheckedDeps 是否已经检查过依赖（标记文件 7 天后过期）
func hasCheckedDeps() bool {
	p := depsMarkerPath()
	if p == "" {
		return false
	}
	info, err := os.Stat(p)
	if err != nil {
		return false
	}
	// 7 天后过期，重新检测
	return time.Since(info.ModTime()) < 7*24*time.Hour
}

// markDepsChecked 标记依赖已检查
func markDepsChecked() error {
	p := depsMarkerPath()
	if p == "" {
		return nil
	}
	dir := filepath.Dir(p)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(time.Now().Format(time.RFC3339)), 0644)
}
