package tasks

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var (
	ErrInvalidTitle = errors.New("task title must not be empty")
	ErrNotFound     = errors.New("task not found")
)

type Task struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

type persistedState struct {
	NextID int    `json:"next_id"`
	Tasks  []Task `json:"tasks"`
}

type Store struct {
	mu     sync.Mutex
	nextID int
	tasks  []Task
}

func NewStore() *Store {
	return &Store{
		nextID: 1,
		tasks:  []Task{},
	}
}

func (s *Store) Create(title string) (Task, error) {
	trimmed := strings.TrimSpace(title)
	if trimmed == "" {
		return Task{}, ErrInvalidTitle
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	task := Task{
		ID:        fmt.Sprintf("task-%04d", s.nextID),
		Title:     trimmed,
		Done:      false,
		CreatedAt: time.Now().UTC(),
	}
	s.nextID++
	s.tasks = append(s.tasks, task)
	return task, nil
}

func (s *Store) List() []Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Task, len(s.tasks))
	copy(out, s.tasks)
	return out
}

func (s *Store) Get(id string) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, task := range s.tasks {
		if task.ID == id {
			return task, nil
		}
	}
	return Task{}, ErrNotFound
}

func (s *Store) Complete(id string) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			s.tasks[i].Done = true
			return s.tasks[i], nil
		}
	}
	return Task{}, ErrNotFound
}

func LoadFile(path string) (*Store, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return NewStore(), nil
	}
	if err != nil {
		return nil, err
	}
	var state persistedState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, err
	}
	if state.NextID < 1 {
		state.NextID = len(state.Tasks) + 1
	}
	if state.Tasks == nil {
		state.Tasks = []Task{}
	}
	return &Store{
		nextID: state.NextID,
		tasks:  state.Tasks,
	}, nil
}

func (s *Store) SaveFile(path string) error {
	s.mu.Lock()
	state := persistedState{
		NextID: s.nextID,
		Tasks:  make([]Task, len(s.tasks)),
	}
	copy(state.Tasks, s.tasks)
	s.mu.Unlock()

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tasksvc-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return os.Rename(tmpPath, path)
}
