package cmd

import (
	"encoding/json"
	"fmt"
	"time"

	"example.com/gotodo/store"
	"github.com/spf13/cobra"
)

var (
	addPriority int
	addDueStr   string
)

var addCmd = &cobra.Command{
	Use:   "add <title>",
	Short: "添加任务",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := store.Load()
		if err != nil { return err }

		var due *time.Time
		if addDueStr != "" {
			d, err := time.Parse(store.DateLayout, addDueStr)
			if err != nil { return fmt.Errorf("日期格式应为 %s", store.DateLayout) }
			due = &d
		}
		if addPriority < 1 || addPriority > 5 {
			return fmt.Errorf("priority 应在 1…5")
		}

		t := s.Add(joinArgs(args), addPriority, due)
		if err := s.Save(); err != nil { return err }

		if flagJSON {
			b, _ := json.MarshalIndent(t, "", "  ")
			fmt.Println(string(b))
		} else {
			fmt.Println(ok("✅ 已添加 #%d: %s", t.ID, t.Title))
		}
		return nil
	},
}

func init() {
	addCmd.Flags().IntVarP(&addPriority, "priority", "p", 3, "优先级(1-5)")
	addCmd.Flags().StringVar(&addDueStr, "due", "", "截止日期(YYYY-MM-DD)")
	rootCmd.AddCommand(addCmd)
}

func joinArgs(v []string) string {
	if len(v) == 1 { return v[0] }
	out := v[0]
	for i := 1; i < len(v); i++ { out += " " + v[i] }
	return out
}
