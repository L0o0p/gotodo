package cmd

import (
	"encoding/json"
	"fmt"
	"time"

	"example.com/gotodo/store"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "列出任务",
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := store.Load()
		if err != nil { return err }
		items := s.List(flagAll)

		if flagJSON {
			b, _ := json.MarshalIndent(items, "", "  ")
			fmt.Println(string(b))
			return nil
		}
		if len(items) == 0 {
			fmt.Println(warn("（空）没有任务"))
			return nil
		}
		now := time.Now().Truncate(24 * time.Hour)

		fmt.Println(title("📋 任务清单"))
		for _, t := range items {
			status := " "
			if t.Done { status = "✔" }
			dueTxt := "-"
			if t.Due != nil {
				diff := t.Due.Truncate(24*time.Hour).Sub(now).Hours() / 24
				switch {
				case diff < 0:
					dueTxt = errc("%s (逾期 %dd)", t.Due.Format(store.DateLayout), int(-diff))
				case diff == 0:
					dueTxt = warn("%s (今天)", t.Due.Format(store.DateLayout))
				default:
					dueTxt = ok("%s (+%dd)", t.Due.Format(store.DateLayout), int(diff))
				}
			}
			fmt.Printf("#%-3d [%s] P%d  %-18s  %s\n", t.ID, status, t.Priority, dueTxt, t.Title)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
