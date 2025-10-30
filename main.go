package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	storageFileName = ".todo.json"
	dateLayout      = "2006-01-02"
)

type Task struct {
	ID        int        `json:"id"`
	Title     string     `json:"title"`
	Priority  int        `json:"priority"` // 1(最高) - 5(最低)
	Due       *time.Time `json:"due,omitempty"`
	Done      bool       `json:"done"`
	CreatedAt time.Time  `json:"created_at"`
	DoneAt    *time.Time `json:"done_at,omitempty"`
}

type Store struct {
	Path  string `json:"-"`
	Tasks []Task `json:"tasks"`
}

func defaultStorePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, storageFileName), nil
}

func loadStore() (*Store, error) {
	path, err := defaultStorePath()
	if err != nil {
		return nil, err
	}
	s := &Store{Path: path, Tasks: []Task{}}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if len(b) == 0 {
		return s, nil
	}
	if err := json.Unmarshal(b, s); err != nil {
		return nil, err
	}
	s.Path = path
	return s, nil
}

func (s *Store) save() error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.Path, b, 0o600)
}

func (s *Store) nextID() int {
	max := 0
	for _, t := range s.Tasks {
		if t.ID > max {
			max = t.ID
		}
	}
	return max + 1
}

func parseDatePtr(v string) (*time.Time, error) {
	if v == "" {
		return nil, nil
	}
	d, err := time.Parse(dateLayout, v)
	if err != nil {
		return nil, fmt.Errorf("日期格式应为 %s", dateLayout)
	}
	return &d, nil
}

func cmdAdd(args []string, s *Store) error {
	fs := flag.NewFlagSet("add", flag.ExitOnError)
	priority := fs.Int("p", 3, "优先级(1-5)")
	dueStr := fs.String("due", "", "截止日期(YYYY-MM-DD)")
	fs.Usage = func() {
		fmt.Println("用法: add <title> [-p 1-5] [--due YYYY-MM-DD]")
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	rest := fs.Args()
	if len(rest) == 0 {
		return fmt.Errorf("缺少 title")
	}
	title := strings.Join(rest, " ")
	due, err := parseDatePtr(*dueStr)
	if err != nil {
		return err
	}
	if *priority < 1 || *priority > 5 {
		return fmt.Errorf("priority 应在 1…5")
	}
	task := Task{
		ID:        s.nextID(),
		Title:     title,
		Priority:  *priority,
		Due:       due,
		Done:      false,
		CreatedAt: time.Now(),
	}
	s.Tasks = append(s.Tasks, task)
	if err := s.save(); err != nil {
		return err
	}
	fmt.Printf("✅ 已添加 #%d: %s\n", task.ID, task.Title)
	return nil
}

func cmdList(args []string, s *Store) error {
	fs := flag.NewFlagSet("list", flag.ExitOnError)
	all := fs.Bool("a", false, "显示所有(包含已完成)")
	all2 := fs.Bool("all", false, "同 -a")
	asJSON := fs.Bool("json", false, "以 JSON 输出")
	if err := fs.Parse(args); err != nil {
		return err
	}
	showAll := *all || *all2

	var items []Task
	for _, t := range s.Tasks {
		if showAll || !t.Done {
			items = append(items, t)
		}
	}
	// 排序：未完成优先、优先级、截止日期、创建时间
	sort.Slice(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if a.Done != b.Done {
			return !a.Done
		}
		if a.Priority != b.Priority {
			return a.Priority < b.Priority
		}
		var ad, bd time.Time
		if a.Due != nil {
			ad = *a.Due
		}
		if b.Due != nil {
			bd = *b.Due
		}
		if !ad.Equal(bd) {
			// 空日期排到后面
			if a.Due == nil {
				return false
			}
			if b.Due == nil {
				return true
			}
			return ad.Before(bd)
		}
		return a.CreatedAt.Before(b.CreatedAt)
	})

	if *asJSON {
		b, _ := json.MarshalIndent(items, "", "  ")
		fmt.Println(string(b))
		return nil
	}

	if len(items) == 0 {
		fmt.Println("（空）没有任务")
		return nil
	}

	now := time.Now().Truncate(24 * time.Hour)
	for _, t := range items {
		status := " "
		if t.Done {
			status = "✔"
		}
		due := "-"
		if t.Due != nil {
			diff := t.Due.Truncate(24 * time.Hour).Sub(now).Hours() / 24
			switch {
			case diff < 0:
				due = fmt.Sprintf("%s (逾期 %dd)", t.Due.Format(dateLayout), int(-diff))
			case diff == 0:
				due = fmt.Sprintf("%s (今天)", t.Due.Format(dateLayout))
			default:
				due = fmt.Sprintf("%s (+%dd)", t.Due.Format(dateLayout), int(diff))
			}
		}
		fmt.Printf("#%-3d [%s] P%d  %-12s  %s\n", t.ID, status, t.Priority, due, t.Title)
	}
	return nil
}

func findTask(s *Store, id int) (*Task, int) {
	for i := range s.Tasks {
		if s.Tasks[i].ID == id {
			return &s.Tasks[i], i
		}
	}
	return nil, -1
}

func cmdDone(args []string, s *Store) error {
	if len(args) == 0 {
		return fmt.Errorf("用法: done <id>")
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("id 必须是数字")
	}
	t, _ := findTask(s, id)
	if t == nil {
		return fmt.Errorf("未找到任务 #%d", id)
	}
	if t.Done {
		fmt.Printf("已是完成状态: #%d\n", id)
		return nil
	}
	now := time.Now()
	t.Done = true
	t.DoneAt = &now
	if err := s.save(); err != nil {
		return err
	}
	fmt.Printf("🎉 已完成 #%d: %s\n", t.ID, t.Title)
	return nil
}

func cmdRm(args []string, s *Store) error {
	if len(args) == 0 {
		return fmt.Errorf("用法: rm <id>")
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("id 必须是数字")
	}
	_, idx := findTask(s, id)
	if idx < 0 {
		return fmt.Errorf("未找到任务 #%d", id)
	}
	title := s.Tasks[idx].Title
	s.Tasks = append(s.Tasks[:idx], s.Tasks[idx+1:]...)
	if err := s.save(); err != nil {
		return err
	}
	fmt.Printf("🗑️ 已删除 #%d: %s\n", id, title)
	return nil
}

func cmdEdit(args []string, s *Store) error {
	fs := flag.NewFlagSet("edit", flag.ExitOnError)
	title := fs.String("title", "", "新的标题")
	dueStr := fs.String("due", "", "新的截止日期(YYYY-MM-DD)")
	priority := fs.Int("priority", 0, "新的优先级(1-5)")
	undone := fs.Bool("undone", false, "把任务重置为未完成")
	fs.Usage = func() {
		fmt.Println("用法: edit <id> [--title ...] [--due YYYY-MM-DD] [--priority N] [--undone]")
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	rest := fs.Args()
	if len(rest) == 0 {
		return fmt.Errorf("缺少 id")
	}
	id, err := strconv.Atoi(rest[0])
	if err != nil {
		return fmt.Errorf("id 必须是数字")
	}
	t, _ := findTask(s, id)
	if t == nil {
		return fmt.Errorf("未找到任务 #%d", id)
	}

	if *title != "" {
		t.Title = *title
	}
	if fs.Lookup("due").Value.String() != "" {
		if *dueStr == "" {
			t.Due = nil
		} else {
			d, err := parseDatePtr(*dueStr)
			if err != nil {
				return err
			}
			t.Due = d
		}
	}
	if *priority != 0 {
		if *priority < 1 || *priority > 5 {
			return fmt.Errorf("priority 应在 1…5")
		}
		t.Priority = *priority
	}
	if *undone {
		t.Done = false
		t.DoneAt = nil
	}

	if err := s.save(); err != nil {
		return err
	}
	fmt.Printf("✏️ 已更新 #%d\n", id)
	return nil
}

func cmdClear(args []string, s *Store) error {
	fs := flag.NewFlagSet("clear", flag.ExitOnError)
	onlyDone := fs.Bool("done", false, "仅清理已完成")
	all := fs.Bool("all", false, "清空所有")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *all && *onlyDone {
		return fmt.Errorf("--all 与 --done 不能同时使用")
	}
	switch {
	case *all:
		n := len(s.Tasks)
		s.Tasks = nil
		if err := s.save(); err != nil {
			return err
		}
		fmt.Printf("♻️ 已清空 %d 条任务\n", n)
	case *onlyDone:
		var kept []Task
		for _, t := range s.Tasks {
			if !t.Done {
				kept = append(kept, t)
			}
		}
		removed := len(s.Tasks) - len(kept)
		s.Tasks = kept
		if err := s.save(); err != nil {
			return err
		}
		fmt.Printf("🧹 已移除 %d 条已完成任务\n", removed)
	default:
		return fmt.Errorf("请使用 --done 或 --all")
	}
	return nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println(`用法:
  add    添加任务
  list   列出任务
  done   完成任务
  rm     删除任务
  edit   编辑任务
  clear  清理任务
使用: go run . <command> [options]`)
		return
	}
	store, err := loadStore()
	if err != nil {
		fmt.Fprintln(os.Stderr, "加载存储失败:", err)
		os.Exit(1)
	}

	cmd := os.Args[1]
	args := os.Args[2:]
	var runErr error
	switch cmd {
	case "add":
		runErr = cmdAdd(args, store)
	case "list":
		runErr = cmdList(args, store)
	case "done":
		runErr = cmdDone(args, store)
	case "rm":
		runErr = cmdRm(args, store)
	case "edit":
		runErr = cmdEdit(args, store)
	case "clear":
		runErr = cmdClear(args, store)
	default:
		runErr = fmt.Errorf("未知命令: %s", cmd)
	}
	if runErr != nil {
		fmt.Fprintln(os.Stderr, "错误:", runErr)
		os.Exit(1)
	}
}
