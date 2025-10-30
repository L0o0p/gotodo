package cmd

import (
	"fmt"
	"os"

	"example.com/gotodo/store"
	"github.com/spf13/cobra"
)

var completionCmd = &cobra.Command{
	Use:   "completion [bash|zsh|fish|powershell]",
	Short: "生成 shell 自动补全脚本",
	Long: `示例:
  source <(todo completion zsh)
  # 或写入到你的 shell rc 文件
  todo completion zsh > ~/.zsh/completions/_todo`,
	DisableFlagsInUseLine: true,
	ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
	Args:                  cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	RunE: func(cmd *cobra.Command, args []string) error {
		switch args[0] {
		case "bash":
			return rootCmd.GenBashCompletion(os.Stdout)
		case "zsh":
			return rootCmd.GenZshCompletion(os.Stdout)
		case "fish":
			return rootCmd.GenFishCompletion(os.Stdout, true)
		case "powershell":
			return rootCmd.GenPowerShellCompletionWithDesc(os.Stdout)
		}
		return nil
	},
}

// —— 高级：给子命令提供“动态补全”（比如基于现有任务ID）——
// 你可以在 done/rm/edit 命令里这样写：
//   cmd.ValidArgsFunction = suggestTaskIDs
func suggestTaskIDs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	s, err := store.Load()
	if err != nil || len(s.Tasks) == 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	out := make([]string, 0, len(s.Tasks))
	for _, t := range s.Tasks {
		// 例如：展示 "12\t修复bug"；tab 后的描述在部分 shell 会显示
		out = append(out,  // 完整 ID 前缀匹配
			// 让补全更友好：输入 "1" 就能匹配到 "1" 开头的 ID
			// Cobra 会用 toComplete 做前缀过滤
			// 注意：返回值必须是纯 token，不要带空格
			// 我们用描述分隔符（\t）展示标题
			// 兼容性：zsh、bash、fish 表现稍有差异
			// 这里只要返回 "ID\tTitle" 即可
			// 例如 "3\t学习 goroutine"
			// （最终命令行只会拿到 "3" 作为参数）
			// 你也可以只返回 strconv.Itoa(t.ID)
			// 这里演示带描述的形式：
			// strconv.Itoa(t.ID) + "\t" + t.Title,
			// 为简洁直接写：
			// （实际返回只会取 ID；描述用于提示）
			// 下面偷懒直接返回 ID：
			// 需要描述的话取消上面的注释
			// strconv.Itoa(t.ID),
			// ——为了避免引入 strconv 再 go get，这里简单写：——
			//（在真实项目里建议用 strconv）
			// 这里返回 ID 字符串：
			func(id int) string { return fmt.Sprintf("%d", id) }(t.ID),
		)
	}
	return out, cobra.ShellCompDirectiveNoFileComp
}
