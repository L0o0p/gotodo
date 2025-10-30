package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"time"
)

const storageFileName = ".todo.json"
const DateLayout = "2006-01-02"

type Task struct {
	ID        int        `json:"id"`
	Title     string     `json:"title"`
	Priority  int        `json:"priority"` // 1-5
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
	if err != nil { return "", err }
	return filepath.Join(home, storageFileName), nil
}

func Load() (*Store, error) {
	path, err := defaultStorePath()
	if err != nil { return nil, err }
	s := &Store{Path: path}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) || len(b) == 0 {
		s.Tasks = []Task{}
		return s, nil
	}
	if err != nil { return nil, err }
	if err := json.Unmarshal(b, s); err != nil { return nil, err }
	return s, nil
}

func (s *Store) Save() error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil { return err }
	return os.WriteFile(s.Path, b, 0o600)
}

func (s *Store) NextID() int {
	max := 0
	for _, t := range s.Tasks { if t.ID > max { max = t.ID } }
	return max + 1
}

func (s *Store) Add(title string, prio int, due *time.Time) Task {
	t := Task{
		ID: s.NextID(), Title: title, Priority: prio, Due: due,
		CreatedAt: time.Now(),
	}
	s.Tasks = append(s.Tasks, t)
	return t
}

func (s *Store) List(includeDone bool) []Task {
	items := make([]Task, 0, len(s.Tasks))
	for _, t := range s.Tasks {
		if includeDone || !t.Done { items = append(items, t) }
	}
	// 排序：未完成、优先级、截止、创建时间
	sort.Slice(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if a.Done != b.Done { return !a.Done }
		if a.Priority != b.Priority { return a.Priority < b.Priority }
		var ad, bd time.Time
		if a.Due != nil { ad = *a.Due }
		if b.Due != nil { bd = *b.Due }
		if !ad.Equal(bd) {
			if a.Due == nil { return false }
			if b.Due == nil { return true }
			return ad.Before(bd)
		}
		return a.CreatedAt.Before(b.CreatedAt)
	})
	return items
}
