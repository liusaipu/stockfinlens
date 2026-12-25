// Package pyexec 负责在系统中发现可用的 Python 解释器。
//
// 背景：macOS 上从 Finder/Dock 启动的 GUI 进程 PATH 极简（通常只有
// /usr/bin:/bin:/usr/sbin:/sbin），直接 exec.LookPath("python3") 会命中
// 系统自带的 /usr/bin/python3（3.9.x），而用户通过 python.org 安装包、
// Homebrew 或 pyenv 安装的 Python 3.10+ 不在该 PATH 中。
// 因此这里按「项目 .venv → 常见安装位置 → 登录 shell PATH → 当前 PATH」
// 的顺序收集候选，再实际运行 --version 与依赖探测，
// 优先选中「必需依赖齐全」的解释器（依赖齐全 > 版本满足 > 稳定正式版 > .venv > 版本号），
// 保证环境检测与实际运行使用同一套发现逻辑。
package pyexec

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// MinMajor/MinMinor 应用要求的最低 Python 版本（onnxruntime 等依赖要求 3.10+）
	MinMajor = 3
	MinMinor = 10
)

// EnvOverride 允许用户显式指定解释器路径（最高优先级，用于兜底）
const EnvOverride = "STOCKFINLENS_PYTHON"

// 探测单个解释器版本号的最长等待时间，避免异常解释器卡死启动流程
const probeTimeout = 5 * time.Second

// 探测单个解释器依赖是否齐全的最长等待时间
const depsProbeTimeout = 4 * time.Second

// stableWheelMaxMinor 拥有稳定 wheel 生态的最高次版本号。
// 更高的版本（如 3.15 预发布期）在 PyPI 上没有对应的 cp3xx wheel，
// 无法 pip 安装 onnxruntime 等依赖，排序时排在稳定版之后。
const stableWheelMaxMinor = 14

// RequiredModules 判定「依赖齐全」需要 import 成功的核心模块
// （与 deps_manager.go 中 Required=true 的包保持一致）
var RequiredModules = []string{"onnxruntime", "sklearn", "numpy", "pandas", "akshare"}

// prereleaseRe 匹配预发布版本号，如 3.15.0a1 / 3.14.0b2 / 3.13.0rc1
var prereleaseRe = regexp.MustCompile(`(?i)^\d+(\.\d+)*(a|b|rc)\d+$`)

// 登录 shell PATH 探测的最长等待时间，防止交互式 shell 配置卡死
const loginShellTimeout = 4 * time.Second

// Interpreter 一个被实际探测到的 Python 解释器
type Interpreter struct {
	Path       string // 可执行文件路径（原样，未解析符号链接）
	Version    string // `python --version` 原始输出，如 "Python 3.15.1"
	Major      int    // 解析失败时为 0
	Minor      int
	Parsed     bool // 版本号是否成功解析
	Prerelease bool // 是否为 alpha/beta/rc 预发布版
	Venv       bool // 是否位于项目/应用自带的 .venv 中
	DepsReady  bool // 必需依赖（RequiredModules）是否全部可 import
}

// ParseVersion 解析 `python --version` 输出（形如 "Python 3.12.1"）的主次版本号
func ParseVersion(versionOutput string) (major, minor int, ok bool) {
	fields := strings.Fields(strings.TrimSpace(versionOutput))
	if len(fields) < 2 || fields[0] != "Python" {
		return 0, 0, false
	}
	parts := strings.Split(fields[1], ".")
	if len(parts) < 2 {
		return 0, 0, false
	}
	major, err1 := strconv.Atoi(parts[0])
	minor, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return 0, 0, false
	}
	return major, minor, true
}

// VersionMeets 判断 `python --version` 输出是否满足最低要求。
// 无法解析时不误报（例如某些发行版的非标准输出）。
func VersionMeets(versionOutput string, minMajor, minMinor int) bool {
	major, minor, ok := ParseVersion(versionOutput)
	if !ok {
		return true
	}
	if major != minMajor {
		return major > minMajor
	}
	return minor >= minMinor
}

// Meets 判断该解释器是否满足最低版本要求（解析失败视为满足，与 VersionMeets 一致）
func (it Interpreter) Meets(minMajor, minMinor int) bool {
	if !it.Parsed {
		return true
	}
	if it.Major != minMajor {
		return it.Major > minMajor
	}
	return it.Minor >= minMinor
}

// IsPrereleaseVersion 判断 `python --version` 输出是否为 alpha/beta/rc 预发布版
// （如 "Python 3.15.0a1"、"Python 3.14.0rc2"）
func IsPrereleaseVersion(versionOutput string) bool {
	fields := strings.Fields(strings.TrimSpace(versionOutput))
	if len(fields) < 2 || fields[0] != "Python" {
		return false
	}
	return prereleaseRe.MatchString(fields[1])
}

// Stable 判断该解释器是否属于拥有稳定 wheel 生态的正式版
// （3.x 且次版本号不超过 stableWheelMaxMinor，且非预发布）。
// 预发布或过高的版本在 PyPI 上没有 cp3xx wheel，无法安装 onnxruntime 等依赖。
func (it Interpreter) Stable() bool {
	if !it.Parsed || it.Prerelease {
		return false
	}
	return it.Major == 3 && it.Minor <= stableWheelMaxMinor
}

// versionLess 按数值比较版本（3.15 > 3.9，不能用字符串字典序）
func versionLess(a, b Interpreter) bool {
	if a.Major != b.Major {
		return a.Major < b.Major
	}
	return a.Minor < b.Minor
}

// IsWindowsStoreShim 判断路径是否指向 Windows Store 版 Python 的 redirector/shim。
// 该 shim 位于 %LOCALAPPDATA%\Microsoft\WindowsApps 下，非交互执行（如 -m pip）
// 会弹出 Microsoft Store 或直接失败（exit status 9009），无法用于依赖安装。
func IsWindowsStoreShim(p string) bool {
	return strings.Contains(strings.ToLower(filepath.ToSlash(p)), "windowsapps")
}

// appBundleParentDir 检测 macOS .app bundle 结构，返回 .app 的父目录
func appBundleParentDir(exeDir string) string {
	contentsDir := filepath.Dir(exeDir)
	if filepath.Base(contentsDir) != "Contents" {
		return ""
	}
	appDir := filepath.Dir(contentsDir)
	if !strings.HasSuffix(filepath.Base(appDir), ".app") {
		return ""
	}
	return filepath.Dir(appDir)
}

// venvCandidates 项目/应用自带 .venv 中的解释器（最高优先级组）
func venvCandidates() []string {
	var out []string
	addIfExists := func(p string) {
		if p == "" {
			return
		}
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			out = append(out, p)
		}
	}
	if exe, err := os.Executable(); err == nil {
		exe, _ = filepath.EvalSymlinks(exe)
		exeDir := filepath.Dir(exe)
		addIfExists(filepath.Join(exeDir, ".venv", "Scripts", "python.exe"))
		addIfExists(filepath.Join(exeDir, ".venv", "bin", "python3"))
		// macOS .app bundle: .venv 在 .app 同级目录
		if parent := appBundleParentDir(exeDir); parent != "" {
			addIfExists(filepath.Join(parent, ".venv", "bin", "python3"))
		}
		// macOS .app bundle: .venv 在 Contents/Resources 内部
		addIfExists(filepath.Join(exeDir, "..", "Resources", ".venv", "bin", "python3"))
	}
	// 开发模式：仓库根目录的 .venv（pyexec 包目录的上一级）
	if _, b, _, ok := runtime.Caller(0); ok {
		root := filepath.Dir(filepath.Dir(b))
		addIfExists(filepath.Join(root, ".venv", "bin", "python3"))
		addIfExists(filepath.Join(root, ".venv", "Scripts", "python.exe"))
	}
	return out
}

// parseVersionDirName 从目录名解析数值版本，如 "3.15" -> (3, 15, true)
func parseVersionDirName(name string) (major, minor int, ok bool) {
	parts := strings.Split(name, ".")
	if len(parts) < 2 {
		return 0, 0, false
	}
	major, err1 := strconv.Atoi(parts[0])
	minor, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return 0, 0, false
	}
	return major, minor, true
}

// globPythonVersionDirs 展开 base 下按版本号命名的子目录中的 python3，
// 返回按版本数值降序排序的路径（避免 "3.9" 字典序大于 "3.15" 的错误）。
func globPythonVersionDirs(base string) []string {
	entries, err := os.ReadDir(base)
	if err != nil {
		return nil
	}
	type versioned struct {
		path         string
		major, minor int
	}
	var found []versioned
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		major, minor, ok := parseVersionDirName(e.Name())
		if !ok {
			continue
		}
		p := filepath.Join(base, e.Name(), "bin", "python3")
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			found = append(found, versioned{p, major, minor})
		}
	}
	sort.Slice(found, func(i, j int) bool {
		if found[i].major != found[j].major {
			return found[i].major > found[j].major
		}
		return found[i].minor > found[j].minor
	})
	out := make([]string, 0, len(found))
	for _, f := range found {
		out = append(out, f.path)
	}
	return out
}

// globHomebrewPythons 展开 /opt/homebrew/opt/python@*/bin/python3 之类的路径，按版本降序
func globHomebrewPythons(optDir string) []string {
	matches, _ := filepath.Glob(filepath.Join(optDir, "python@*", "bin", "python3"))
	type versioned struct {
		path         string
		major, minor int
	}
	var found []versioned
	for _, m := range matches {
		// 目录形如 python@3.12
		name := filepath.Base(filepath.Dir(filepath.Dir(m)))
		ver := strings.TrimPrefix(name, "python@")
		major, minor, ok := parseVersionDirName(ver)
		if !ok {
			continue
		}
		found = append(found, versioned{m, major, minor})
	}
	sort.Slice(found, func(i, j int) bool {
		if found[i].major != found[j].major {
			return found[i].major > found[j].major
		}
		return found[i].minor > found[j].minor
	})
	out := make([]string, 0, len(found))
	for _, f := range found {
		out = append(out, f.path)
	}
	return out
}

// loginShellLookPath 通过用户的登录交互 shell 获取真实 PATH 中的解释器路径。
// GUI 进程（Finder/Dock 启动）PATH 极简，用户的真实 PATH 写在
// .zprofile/.zshrc 或 /etc/paths.d/ 中，只能通过登录 shell 拿到。
// 设置超时防止交互式 shell 配置（如等待输入的插件）卡死启动流程。
func loginShellLookPath(name string) string {
	if runtime.GOOS == "windows" {
		return ""
	}
	shell := os.Getenv("SHELL")
	if shell == "" {
		if runtime.GOOS == "darwin" {
			shell = "/bin/zsh"
		} else {
			shell = "/bin/bash"
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), loginShellTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, shell, "-lic", "command -v "+name)
	setHideWindow(cmd)
	// 丢弃 stderr：交互式 shell 常输出 job control 等警告
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	// .zshrc 可能向 stdout 打印内容，`command -v` 的输出在最后，取最后一个非空行
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		p := strings.TrimSpace(lines[i])
		if p == "" || !filepath.IsAbs(p) {
			continue
		}
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	return ""
}

// unixCandidates macOS / Linux 常见安装位置（不含 .venv）
func unixCandidates() []string {
	var out []string
	// python.org 官方安装包：Apple Silicon 装到 /Library，Intel 装到 /usr/local
	for _, base := range []string{
		"/Library/Frameworks/Python.framework/Versions",
		"/usr/local/Frameworks/Python.framework/Versions",
	} {
		out = append(out, globPythonVersionDirs(base)...)
	}
	// Homebrew（Apple Silicon / Intel）
	out = append(out, "/opt/homebrew/bin/python3", "/usr/local/bin/python3")
	out = append(out, globHomebrewPythons("/opt/homebrew/opt")...)
	out = append(out, globHomebrewPythons("/usr/local/opt")...)
	// pyenv
	if home, err := os.UserHomeDir(); err == nil {
		out = append(out, filepath.Join(home, ".pyenv", "shims", "python3"))
		out = append(out, globPythonVersionDirs(filepath.Join(home, ".pyenv", "versions"))...)
	}
	// 用户登录 shell 的 PATH（覆盖 conda、自编译等任意安装位置）
	if p := loginShellLookPath("python3"); p != "" {
		out = append(out, p)
	}
	// 当前进程 PATH（终端开发场景）
	if p, err := exec.LookPath("python3"); err == nil {
		out = append(out, p)
	}
	if p, err := exec.LookPath("python"); err == nil {
		out = append(out, p)
	}
	return out
}

// windowsCandidates Windows 常见安装位置（不含 .venv）
// 优先 python.org 官方安装路径，Windows Store shim 排在最后
func windowsCandidates() []string {
	var out []string
	// python.org 官方安装器默认路径（用户级）
	if home, err := os.UserHomeDir(); err == nil {
		for _, ver := range []string{"Python314", "Python313", "Python312", "Python311", "Python310", "Python39"} {
			out = append(out, filepath.Join(home, "AppData", "Local", "Programs", "Python", ver, "python.exe"))
		}
	}
	// 系统级路径
	for _, root := range []string{`C:\`, `C:\Program Files\`, `C:\Program Files (x86)\`} {
		for _, ver := range []string{"Python314", "Python313", "Python312", "Python311", "Python310", "Python39"} {
			out = append(out, filepath.Join(root, ver, "python.exe"))
		}
	}
	var existing []string
	for _, p := range out {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			existing = append(existing, p)
		}
	}
	out = existing

	// where 命令查找，优先非 Windows Store 路径
	if whereOut, err := exec.Command("where", "python").Output(); err == nil {
		var storeShims []string
		for _, p := range strings.Split(strings.TrimSpace(string(whereOut)), "\n") {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			if IsWindowsStoreShim(p) {
				storeShims = append(storeShims, p)
				continue
			}
			out = append(out, p)
		}
		out = append(out, storeShims...)
	}
	// PATH 中查找，同样把 Windows Store shim 排到最后
	var storeShims []string
	for _, name := range []string{"python", "python3", "py"} {
		if p, err := exec.LookPath(name); err == nil {
			if IsWindowsStoreShim(p) {
				storeShims = append(storeShims, p)
			} else {
				out = append(out, p)
			}
		}
	}
	out = append(out, storeShims...)
	return out
}

// candidates 收集全部候选路径（去重，保持优先级顺序）
func candidates() (venv, system []string) {
	venv = venvCandidates()
	if runtime.GOOS == "windows" {
		system = windowsCandidates()
	} else {
		system = unixCandidates()
	}
	seen := make(map[string]bool)
	dedup := func(in []string) []string {
		out := in[:0]
		for _, p := range in {
			key := p
			if resolved, err := filepath.EvalSymlinks(p); err == nil {
				key = resolved
			}
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, p)
		}
		return out
	}
	return dedup(venv), dedup(system)
}

// probeVersion 运行 `python --version` 获取版本输出（带超时）
func probeVersion(path string) string {
	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--version")
	setHideWindow(cmd)
	// 部分 Python 将版本输出到 stderr（旧版），合并读取
	out, err := cmd.CombinedOutput()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// Discover 探测系统中所有可用的 Python 解释器，返回按推荐程度排序的列表。
// 若设置了 STOCKFINLENS_PYTHON 环境变量，则只探测该解释器
// （用户显式指定优先，不校验版本、不做依赖筛选）。
// 排序规则见 sortByPreference。
func Discover(minMajor, minMinor int) []Interpreter {
	if override := strings.TrimSpace(os.Getenv(EnvOverride)); override != "" {
		if info, err := os.Stat(override); err == nil && !info.IsDir() {
			return []Interpreter{probe(override, true)}
		}
	}

	venvPaths, systemPaths := candidates()
	return discoverFromPaths(venvPaths, systemPaths, minMajor, minMinor)
}

// discoverFromPaths 对给定候选路径做版本与依赖探测并排序（独立出来便于测试）
func discoverFromPaths(venvPaths, systemPaths []string, minMajor, minMinor int) []Interpreter {
	var interpreters []Interpreter
	for _, p := range venvPaths {
		interpreters = append(interpreters, probe(p, true))
	}
	for _, p := range systemPaths {
		interpreters = append(interpreters, probe(p, false))
	}

	// 依赖探测：只跑可执行且非 Windows Store shim 的解释器，
	// 结果按路径+mtime 做进程内缓存，重复调用不会重复起子进程
	for i := range interpreters {
		it := &interpreters[i]
		if it.Version == "" || IsWindowsStoreShim(it.Path) {
			continue
		}
		it.DepsReady = DepsReady(it.Path)
	}

	sortByPreference(interpreters, minMajor, minMinor)
	return interpreters
}

// sortByPreference 按推荐使用程度排序解释器（探测与运行共用，保证选中同一个解释器）：
//  1. 必需依赖齐全的排在前（升级前依赖装在低版本 Python 上的用户能自动落回可用的解释器）；
//  2. 同档内满足最低版本要求的排在前；
//  3. 同档内稳定正式版（3.10–3.14，非 alpha/beta/rc）优先于预发布/无稳定 wheel 生态的版本；
//  4. 同档内项目 .venv 优先（加分项，但不能压过依赖齐全与显式 override）；
//  5. 版本号可解析的排在不可解析的前面，其余按版本数值降序
//     （3.15 > 3.9，不能用字符串字典序）。
func sortByPreference(interpreters []Interpreter, minMajor, minMinor int) {
	sort.SliceStable(interpreters, func(i, j int) bool {
		a, b := interpreters[i], interpreters[j]
		if a.DepsReady != b.DepsReady {
			return a.DepsReady
		}
		aMeets, bMeets := a.Meets(minMajor, minMinor), b.Meets(minMajor, minMinor)
		if aMeets != bMeets {
			return aMeets
		}
		aStable, bStable := a.Stable(), b.Stable()
		if aStable != bStable {
			return aStable
		}
		if a.Venv != b.Venv {
			return a.Venv
		}
		// 版本未解析的排在已解析的后面
		if a.Parsed != b.Parsed {
			return a.Parsed
		}
		return versionLess(b, a)
	})
}

// probe 实际运行解释器获取版本信息
func probe(path string, venv bool) Interpreter {
	it := Interpreter{Path: path, Venv: venv}
	it.Version = probeVersion(path)
	it.Major, it.Minor, it.Parsed = ParseVersion(it.Version)
	it.Prerelease = IsPrereleaseVersion(it.Version)
	return it
}

// depsProbeEntry 依赖探测结果的缓存项，按可执行文件 mtime+size 失效
type depsProbeEntry struct {
	ready   bool
	modTime time.Time
	size    int64
}

var depsProbeCache = struct {
	sync.Mutex
	m map[string]depsProbeEntry
}{m: make(map[string]depsProbeEntry)}

// DepsReady 探测解释器是否已装齐全部必需依赖（RequiredModules 一次 import 合并检查）。
// 结果做进程内缓存，以解析符号链接后的路径为 key、按 mtime+size 失效，
// 因此运行时反复调用 FindOrFallback 不会重复起子进程。
func DepsReady(path string) bool {
	key := path
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		key = resolved
	}
	var modTime time.Time
	var size int64
	if info, err := os.Stat(key); err == nil {
		modTime = info.ModTime()
		size = info.Size()
	}

	depsProbeCache.Lock()
	if e, ok := depsProbeCache.m[key]; ok && e.modTime.Equal(modTime) && e.size == size {
		depsProbeCache.Unlock()
		return e.ready
	}
	depsProbeCache.Unlock()

	ready := probeDeps(path)

	depsProbeCache.Lock()
	depsProbeCache.m[key] = depsProbeEntry{ready: ready, modTime: modTime, size: size}
	depsProbeCache.Unlock()
	return ready
}

// probeDeps 用一条 `python -c "import ..."` 合并检查全部必需模块
func probeDeps(path string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), depsProbeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "-c", "import "+strings.Join(RequiredModules, ", "))
	cmd.Env = append(os.Environ(),
		"TQDM_DISABLE=1", "PYTHONUNBUFFERED=1", "PYTHONIOENCODING=utf-8")
	setHideWindow(cmd)
	return cmd.Run() == nil
}

// Find 返回最推荐使用的解释器路径；找不到时返回空字符串
func Find(minMajor, minMinor int) string {
	all := Discover(minMajor, minMinor)
	if len(all) == 0 {
		return ""
	}
	return all[0].Path
}

// FindOrFallback 返回最推荐的解释器路径；找不到时退回命令名，
// 让下游 exec 报错信息保持可读
func FindOrFallback(minMajor, minMinor int) string {
	if p := Find(minMajor, minMinor); p != "" {
		return p
	}
	if runtime.GOOS == "windows" {
		return "python"
	}
	return "python3"
}
