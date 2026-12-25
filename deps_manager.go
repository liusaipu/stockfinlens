package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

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
	// SuggestedPython 已装齐必需依赖的其他解释器（选中解释器缺包时给出，可为空）
	SuggestedPython string `json:"suggestedPython"`
	// SuggestedHint 指向 SuggestedPython 的可操作提示（含 STOCKFINLENS_PYTHON 设置方法）
	SuggestedHint string `json:"suggestedHint"`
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
		fillSuggestedPython(result, interpreters[1:])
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

	// 跨解释器兜底：选中的解释器缺必需包时，扫描其余解释器是否已装齐依赖，
	// 若有则给出可操作的提示（设置 STOCKFINLENS_PYTHON 后重启）。
	// 依赖探测结果在 pyexec 内有缓存，这里不会重复起子进程。
	if !allReady {
		fillSuggestedPython(result, interpreters[1:])
	}
	return result
}

// fillSuggestedPython 在候选解释器中找出一个已装齐必需依赖的，
// 把路径与「设置 STOCKFINLENS_PYTHON 后重启」的提示写入结果
func fillSuggestedPython(result *PythonEnvResult, candidates []pyexec.Interpreter) {
	for _, it := range candidates {
		if it.Version == "" || isWindowsStorePython(it.Path) {
			continue
		}
		if !pyexec.DepsReady(it.Path) {
			continue
		}
		result.SuggestedPython = it.Path
		version := it.Version
		if version == "" {
			version = "版本未知"
		}
		result.SuggestedHint = fmt.Sprintf(
			"检测到解释器 %s（%s）已装齐全部必需依赖。可设置环境变量 %s=%s 后重启本应用直接使用它（macOS 可执行：launchctl setenv %s %s）。",
			it.Path, version, pyexec.EnvOverride, it.Path, pyexec.EnvOverride, it.Path)
		return
	}
}

// InstallPythonPackages 安装指定的 Python 包，返回实时输出
func InstallPythonPackages(python string, packages []string, onOutput func(string)) error {
	// Windows Store shim 无法运行 pip（会触发 exit status 9009），直接给出可操作的指引。
	// WindowsApps 路径本身即足以判定，无需依赖 GOOS（也便于测试）。
	if pathIsWindowsStoreShim(python) {
		return fmt.Errorf("检测到 Windows Store 版 Python（%s），它不支持命令行 pip 安装（会导致 exit status 9009）。请卸载后从 https://www.python.org/downloads/ 安装 Python %d.%d+ 并勾选 \"Add Python to PATH\"，重启本应用后重试", python, minPythonMajor, minPythonMinor)
	}
	// 安装前确认 pip 可用，缺失时先尝试 ensurepip 自动修复
	if err := ensurePip(python); err != nil {
		return err
	}

	args := []string{"-m", "pip", "install"}
	// venv 内 pip 会拒绝 --user；非 venv（如 python.org / 系统 Python）加 --user
	// 避免对 root 所有的 site-packages 目录的权限问题
	if !pythonInVenv(python) {
		args = append(args, "--user")
	}
	args = append(args, packages...)
	cmd := exec.Command(python, args...)
	cmd.Env = append(os.Environ(),
		"PYTHONIOENCODING=utf-8", "TQDM_DISABLE=1", "PYTHONUNBUFFERED=1")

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

	// 保留输出尾部，失败时附进错误信息，让用户看到真实失败原因
	tail := &tailBuffer{}
	pump := func(r io.Reader) {
		buf := make([]byte, 1024)
		for {
			n, err := r.Read(buf)
			if n > 0 {
				tail.Write(buf[:n])
				if onOutput != nil {
					onOutput(string(buf[:n]))
				}
			}
			if err != nil {
				break
			}
		}
	}
	go pump(stdout)
	go pump(stderr)

	if err := cmd.Wait(); err != nil {
		if out := strings.TrimSpace(tail.String()); out != "" {
			return fmt.Errorf("%w\npip 输出尾部:\n%s", err, out)
		}
		return err
	}
	return nil
}

// pipOutputTailSize pip 输出尾部保留的最大字节数（附进安装失败的错误信息）
const pipOutputTailSize = 4096

// tailBuffer 并发安全地保留输出流的最后 pipOutputTailSize 字节
type tailBuffer struct {
	mu  sync.Mutex
	buf []byte
}

func (t *tailBuffer) Write(p []byte) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.buf = append(t.buf, p...)
	if len(t.buf) > pipOutputTailSize {
		t.buf = append([]byte(nil), t.buf[len(t.buf)-pipOutputTailSize:]...)
	}
}

func (t *tailBuffer) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(t.buf)
}

// ensurePip 确认解释器的 pip 可用；缺失时先尝试 `python -m ensurepip --upgrade`，
// 仍不可用则返回明确的错误提示，而不是让 pip install 直接以 exit status 1 失败
func ensurePip(python string) error {
	if runPipVersion(python) == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, python, "-m", "ensurepip", "--upgrade")
	cmd.Env = append(os.Environ(),
		"PYTHONIOENCODING=utf-8", "TQDM_DISABLE=1", "PYTHONUNBUFFERED=1")
	setHideWindow(cmd)
	out, ensureErr := cmd.CombinedOutput()
	if err := runPipVersion(python); err != nil {
		detail := strings.TrimSpace(string(out))
		if ensureErr != nil {
			return fmt.Errorf("该 Python 环境缺少 pip，自动修复（ensurepip）失败: %v\n%s\n请手动执行 `%s -m ensurepip --upgrade` 或重新安装 Python 后重试", ensureErr, detail, python)
		}
		return fmt.Errorf("该 Python 环境缺少 pip 且 ensurepip 后仍不可用。请手动执行 `%s -m ensurepip --upgrade` 或重新安装 Python 后重试", python)
	}
	return nil
}

// runPipVersion 检查 `python -m pip --version` 是否可用
func runPipVersion(python string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, python, "-m", "pip", "--version")
	cmd.Env = append(os.Environ(),
		"PYTHONIOENCODING=utf-8", "TQDM_DISABLE=1", "PYTHONUNBUFFERED=1")
	setHideWindow(cmd)
	return cmd.Run()
}

// pythonInVenv 判断解释器是否位于虚拟环境中（venv 内 pip 会拒绝 --user）
func pythonInVenv(python string) bool {
	p := python
	if resolved, err := filepath.EvalSymlinks(p); err == nil {
		p = resolved
	}
	// 标准 venv/virtualenv 布局：<venv>/bin/python 或 <venv>/Scripts/python.exe，
	// pyvenv.cfg 位于 <venv>/ 根目录
	venvDir := filepath.Dir(filepath.Dir(p))
	if info, err := os.Stat(filepath.Join(venvDir, "pyvenv.cfg")); err == nil && !info.IsDir() {
		return true
	}
	// 旧版 virtualenv 等布局兜底：询问解释器自身
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, python, "-c",
		"import sys; print('yes' if sys.prefix != sys.base_prefix else 'no')")
	cmd.Env = append(os.Environ(),
		"PYTHONIOENCODING=utf-8", "TQDM_DISABLE=1", "PYTHONUNBUFFERED=1")
	setHideWindow(cmd)
	out, err := cmd.Output()
	return err == nil && strings.TrimSpace(string(out)) == "yes"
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
