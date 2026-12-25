package pyexec

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// writeFakePython 生成一个假的 python 可执行脚本，--version 时输出指定版本
func writeFakePython(t *testing.T, dir, name, version string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, name)
	content := "#!/bin/sh\necho \"Python " + version + "\"\n"
	if err := os.WriteFile(p, []byte(content), 0755); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestParseVersion 验证 `python --version` 输出的解析
func TestParseVersion(t *testing.T) {
	cases := []struct {
		in    string
		major int
		minor int
		ok    bool
	}{
		{"Python 3.15.1", 3, 15, true},
		{"Python 3.9.6", 3, 9, true},
		{"Python 3.10.0", 3, 10, true},
		{"Python 4.0.0", 4, 0, true},
		{"Python 3.11", 3, 11, true},
		{"Python", 0, 0, false},
		{"", 0, 0, false},
		{"not a version", 0, 0, false},
	}
	for _, c := range cases {
		major, minor, ok := ParseVersion(c.in)
		if major != c.major || minor != c.minor || ok != c.ok {
			t.Errorf("ParseVersion(%q) = (%d, %d, %v)，期望 (%d, %d, %v)",
				c.in, major, minor, ok, c.major, c.minor, c.ok)
		}
	}
}

// TestVersionMeets 验证最低版本（3.10+）判断
func TestVersionMeets(t *testing.T) {
	cases := []struct {
		in   string
		meet bool
	}{
		{"Python 3.15.1", true},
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
		if got := VersionMeets(c.in, MinMajor, MinMinor); got != c.meet {
			t.Errorf("VersionMeets(%q) = %v，期望 %v", c.in, got, c.meet)
		}
	}
}

// TestVersionLessNumeric 版本比较必须是数值比较：
// 3.15 > 3.9，字符串字典序会给出错误结果（"3.9" > "3.15"）
func TestVersionLessNumeric(t *testing.T) {
	v39 := Interpreter{Major: 3, Minor: 9, Parsed: true}
	v315 := Interpreter{Major: 3, Minor: 15, Parsed: true}
	if !versionLess(v39, v315) {
		t.Error("3.9 应小于 3.15（数值比较）")
	}
	if versionLess(v315, v39) {
		t.Error("3.15 不应小于 3.9（不能按字符串字典序比较）")
	}
}

// TestSortByPreferencePrefersNewest 复现线上 bug 场景：
// /usr/bin/python3 是 3.9（GUI PATH 极简时命中），Python.framework 有 3.15，
// 排序后必须选中 3.15
func TestSortByPreferencePrefersNewest(t *testing.T) {
	interpreters := []Interpreter{
		{Path: "/usr/bin/python3", Version: "Python 3.9.6", Major: 3, Minor: 9, Parsed: true},
		{Path: "/Library/Frameworks/Python.framework/Versions/3.15/bin/python3", Version: "Python 3.15.1", Major: 3, Minor: 15, Parsed: true},
	}
	sortByPreference(interpreters, MinMajor, MinMinor)
	want := "/Library/Frameworks/Python.framework/Versions/3.15/bin/python3"
	if interpreters[0].Path != want {
		t.Errorf("首选解释器应为 %s，实际 %s", want, interpreters[0].Path)
	}
}

// TestSortByPreferenceVenvFirst 满足版本要求时项目 .venv 优先
func TestSortByPreferenceVenvFirst(t *testing.T) {
	venv := Interpreter{Path: "/app/.venv/bin/python3", Version: "Python 3.12.1", Major: 3, Minor: 12, Parsed: true, Venv: true}
	framework := Interpreter{Path: "/Library/Frameworks/Python.framework/Versions/3.15/bin/python3", Version: "Python 3.15.1", Major: 3, Minor: 15, Parsed: true}
	interpreters := []Interpreter{framework, venv}
	sortByPreference(interpreters, MinMajor, MinMinor)
	if interpreters[0].Path != venv.Path {
		t.Errorf("满足版本要求时 .venv 应优先，实际首选 %s", interpreters[0].Path)
	}
	// .venv 版本不满足要求时不再优先
	venvLow := venv
	venvLow.Major, venvLow.Minor = 3, 9
	interpreters = []Interpreter{venvLow, framework}
	sortByPreference(interpreters, MinMajor, MinMinor)
	if interpreters[0].Venv {
		t.Error("版本不满足要求时 .venv 不应优先")
	}
}

// TestSortByPreferenceFallback 所有解释器都低于 3.10 时，返回版本最高的一个，
// 以便检测端如实报告版本（MeetsRequirement=false 由上层判断）
func TestSortByPreferenceFallback(t *testing.T) {
	interpreters := []Interpreter{
		{Path: "/usr/bin/python3", Version: "Python 3.8.10", Major: 3, Minor: 8, Parsed: true},
		{Path: "/opt/homebrew/bin/python3", Version: "Python 3.9.6", Major: 3, Minor: 9, Parsed: true},
	}
	sortByPreference(interpreters, MinMajor, MinMinor)
	if interpreters[0].Path != "/opt/homebrew/bin/python3" {
		t.Errorf("无满足版本的解释器时应返回版本最高的，实际 %s", interpreters[0].Path)
	}
	if interpreters[0].Meets(MinMajor, MinMinor) {
		t.Error("3.9 不应满足 3.10+ 要求")
	}
}

// TestSortByPreferenceUnparsedLast 版本无法解析的排在已解析的后面
func TestSortByPreferenceUnparsedLast(t *testing.T) {
	interpreters := []Interpreter{
		{Path: "/weird/python3", Version: "custom build"},
		{Path: "/usr/bin/python3", Version: "Python 3.12.1", Major: 3, Minor: 12, Parsed: true},
	}
	sortByPreference(interpreters, MinMajor, MinMinor)
	if interpreters[0].Path != "/usr/bin/python3" {
		t.Errorf("已解析版本的解释器应排在未解析的前面，实际 %s", interpreters[0].Path)
	}
}

// TestGlobPythonVersionDirs 验证按版本目录（Python.framework/Versions、pyenv versions）
// 展开时按版本数值降序，而不是字典序（"3.9" 字典序大于 "3.15"）
func TestGlobPythonVersionDirs(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("路径形态为 unix")
	}
	base := t.TempDir()
	for _, ver := range []string{"3.9", "3.15", "3.12", "notaversion"} {
		writeFakePython(t, filepath.Join(base, ver, "bin"), "python3", ver+".0")
	}
	got := globPythonVersionDirs(base)
	if len(got) != 3 {
		t.Fatalf("应展开 3 个有效版本目录，实际 %d: %v", len(got), got)
	}
	wantOrder := []string{"3.15", "3.12", "3.9"}
	for i, ver := range wantOrder {
		want := filepath.Join(base, ver, "bin", "python3")
		if got[i] != want {
			t.Errorf("第 %d 个应为 %s，实际 %s", i, want, got[i])
		}
	}
}

// TestGlobHomebrewPythons 验证 python@* 目录同样按数值版本降序
func TestGlobHomebrewPythons(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("路径形态为 unix")
	}
	opt := t.TempDir()
	for _, ver := range []string{"3.9", "3.15"} {
		writeFakePython(t, filepath.Join(opt, "python@"+ver, "bin"), "python3", ver+".0")
	}
	got := globHomebrewPythons(opt)
	if len(got) != 2 {
		t.Fatalf("应展开 2 个 homebrew python，实际 %d: %v", len(got), got)
	}
	if got[0] != filepath.Join(opt, "python@3.15", "bin", "python3") {
		t.Errorf("3.15 应排在 3.9 前面，实际顺序 %v", got)
	}
}

// TestProbeFakePython 用假脚本验证版本探测与解析
func TestProbeFakePython(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("假 python 为 shell 脚本")
	}
	p := writeFakePython(t, t.TempDir(), "python3", "3.15.1")
	it := probe(p, false)
	if !it.Parsed || it.Major != 3 || it.Minor != 15 {
		t.Errorf("probe 解析失败: %+v", it)
	}
	if !it.Meets(MinMajor, MinMinor) {
		t.Error("3.15 应满足 3.10+ 要求")
	}
}

// TestDiscoverEnvOverride 设置 STOCKFINLENS_PYTHON 时只探测该解释器
func TestDiscoverEnvOverride(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("假 python 为 shell 脚本")
	}
	p := writeFakePython(t, t.TempDir(), "python3", "3.15.1")
	t.Setenv(EnvOverride, p)
	all := Discover(MinMajor, MinMinor)
	if len(all) != 1 || all[0].Path != p {
		t.Fatalf("环境变量指定后应只返回该解释器，实际 %+v", all)
	}
	if all[0].Major != 3 || all[0].Minor != 15 {
		t.Errorf("版本解析错误: %+v", all[0])
	}
}

// TestCandidatesDedup 同一解释器经符号链接重复出现时应去重（由 candidates 内部保证，
// 这里通过 Discover 间接验证去重逻辑不 panic 且结果无重复路径）
func TestDiscoverNoDuplicatePaths(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("依赖 unix 路径形态")
	}
	t.Setenv(EnvOverride, "")
	all := Discover(MinMajor, MinMinor)
	seen := make(map[string]bool)
	for _, it := range all {
		key := it.Path
		if resolved, err := filepath.EvalSymlinks(it.Path); err == nil {
			key = resolved
		}
		if seen[key] {
			t.Errorf("解释器路径重复: %s", it.Path)
		}
		seen[key] = true
	}
}
