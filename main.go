package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// ----------------------------------------------------
// ANSI 颜色定义 (低依赖彩色输出)
// ----------------------------------------------------
const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m" // 错误
	ColorGreen  = "\033[32m" // 成功
	ColorYellow = "\033[33m" // 警告/提示
	ColorBlue   = "\033[34m" // 正在执行
	ColorCyan   = "\033[36m" // 路径/输入
)

// ----------------------------------------------------
// 核心逻辑函数
// ----------------------------------------------------

// logMessage 封装了彩色输出和日志格式。
func logMessage(color, prefix, message string) {
	fmt.Printf("%s[%s]%s %s\n", color, prefix, ColorReset, message)
}

// getInput 提示用户输入并读取一行文本，自动去除首尾空格和换行符。
func getInput(prompt string) string {
	logMessage(ColorYellow, "PROMPT", prompt)
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

// ----------------------------------------------------
// 主执行函数
// ----------------------------------------------------
func main() {
	// 1. 获取 Git 链接
	gitLink := getInput("请输入 Git 仓库 URL (e.g., https://github.com/user/repo.git):")
	if gitLink == "" {
		logMessage(ColorRed, "ERROR", "Git 链接不能为空。程序退出。")
		os.Exit(1)
	}

	// 2. 获取目标目录
	destPath := getInput("请输入目标下载目录 (默认为当前目录下的仓库名):")
	if destPath == "" {
		// 如果用户未指定路径，git clone 会使用仓库名作为目录
		logMessage(ColorYellow, "WARN", "未指定目录，将使用默认仓库名作为目标路径。")
	}

	// 3. 执行 Git Clone
	logMessage(ColorBlue, "START", fmt.Sprintf("开始克隆 [%s] 到目录 [%s%s%s]...", ColorCyan, destPath, ColorReset, gitLink))

	// 构建命令
	var cmd *exec.Cmd
	if destPath != "" {
		// 如果提供了目标目录
		cmd = exec.Command("git", "clone", gitLink, destPath)
	} else {
		// 如果未提供目标目录
		cmd = exec.Command("git", "clone", gitLink)
	}

	// **关键：实时输出日志**
	// 将 Git 命令的 stdout 和 stderr 连接到我们程序的 stdout 和 stderr，
	// 这样用户就能实时看到克隆进度、警告和错误信息。
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// 运行命令
	err := cmd.Run()

	// 4. 处理结果
	if err != nil {
		logMessage(ColorRed, "FAILURE", fmt.Sprintf("Git 克隆失败! 错误: %v", err))
		// 如果命令运行失败，通常是因为 git 命令不存在、权限问题或网络问题
		if exitError, ok := err.(*exec.ExitError); ok {
			logMessage(ColorRed, "FAILURE", fmt.Sprintf("Git 进程退出码: %d", exitError.ExitCode()))
		}
		os.Exit(1)
	}

	// 成功消息
	logMessage(ColorGreen, "SUCCESS", "Git 仓库克隆完成！")
	logMessage(ColorGreen, "SUCCESS", fmt.Sprintf("目标路径: %s%s%s", ColorCyan, destPath, ColorReset))
}
