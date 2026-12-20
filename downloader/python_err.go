package downloader

import (
	"errors"
	"fmt"
	"os/exec"
)

// wrapPythonExecErr 将 Python 子进程常见失败转换为用户可操作的提示。
// context 为功能名（如 "政策库更新"），err 为 nil 时返回 nil。
func wrapPythonExecErr(context string, err error) error {
	if err == nil {
		return nil
	}
	// Python 可执行文件不存在（未安装或未加入 PATH）
	if errors.Is(err, exec.ErrNotFound) {
		return fmt.Errorf("%s失败: 未检测到 Python 运行环境。请安装 Python 3.10+ 后，在「设置 → 数据 → 检测运行环境」中确认", context)
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		// Windows Store 版 Python 是 redirector/shim，非交互执行会失败
		if exitErr.ExitCode() == 9009 {
			return fmt.Errorf("%s失败: 检测到 Windows Store 版 Python，无法自动运行脚本（exit status 9009）。请从 https://www.python.org/downloads/ 安装 Python 3.10+ 并勾选 \"Add Python to PATH\" 后重试", context)
		}
		if len(exitErr.Stderr) > 0 {
			return fmt.Errorf("%s失败: %v, stderr: %s", context, err, string(exitErr.Stderr))
		}
	}
	return fmt.Errorf("%s失败: %v", context, err)
}
