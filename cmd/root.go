package cmd

import (
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var (
	flagJSON bool
	flagAll  bool

	// 统一风格
	ok    = color.New(color.FgGreen).SprintfFunc()
	warn  = color.New(color.FgYellow).SprintfFunc()
	errc  = color.New(color.FgRed).SprintfFunc()
	title = color.New(color.FgCyan, color.Bold).SprintfFunc()
)

var rootCmd = &cobra.Command{
	Use:   "todo",
	Short: "一个专业风格的 Todo 命令行工具 (Go + Cobra)",
	Long:  "支持子命令、彩色输出、shell 自动补全的 Todo CLI。",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, errc("Error: %v", err))
		os.Exit(1)
	}
}

func init() {
	// 全局 flags（子命令可继承）
	rootCmd.PersistentFlags().BoolVar(&flagJSON, "json", false, "以 JSON 输出")
	rootCmd.PersistentFlags().BoolVarP(&flagAll, "all", "a", false, "显示所有（含已完成）")

	// 提供 `todo completion ...`
	rootCmd.AddCommand(completionCmd)
}
