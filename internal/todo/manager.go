package todo

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"time"
)

type Task struct {
	ID   string
	Text string
	Done bool
	Tag  string
	UpTo string
}

type Manager struct {
	fileName string
}

func NewManager(fileName string) *Manager {
	return &Manager{
		fileName: fileName,
	}
}

func (m *Manager) getTasks() (map[string]Task, error) {
	file, err := os.Open(m.fileName)
	if err != nil {
		if os.IsNotExist(err) {
			return make(map[string]Task), nil
		}
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	var tasks map[string]Task
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&tasks); err != nil {
		return make(map[string]Task), nil
	}

	if tasks == nil {
		tasks = make(map[string]Task)
	}

	return tasks, nil
}

func (m *Manager) writeTasks(tasks map[string]Task) error {
	file, err := os.Create(m.fileName)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ") // Pretty print JSON
	if err := encoder.Encode(tasks); err != nil {
		return fmt.Errorf("failed to encode JSON: %w", err)
	}

	return nil
}

func (m *Manager) ReadTasks() {
	tasks, err := m.getTasks()
	if err != nil {
		fmt.Printf("Error reading JSON: %v\n", err)
		return
	}

	if len(tasks) == 0 {
		fmt.Println("No tasks found")
		return
	}

	ids := make([]string, 0, len(tasks))
	for id := range tasks {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	fmt.Println("\n=== Todos ===")
	for i, id := range ids {
		task := tasks[id]
		doneStatus := "false"
		if task.Done {
			doneStatus = "true"
		}
		fmt.Printf("%d. ID: %s | Text: %s | Done: %s | Tag: %s | UpTo: %s\n",
			i+1, task.ID, task.Text, doneStatus, task.Tag, task.UpTo)
	}
	fmt.Println()
}

func (m *Manager) GenerateID() string {
	return strconv.FormatInt(time.Now().UnixNano(), 10)
}

func (m *Manager) Add(task Task) (Task, error) {
	tasks, err := m.getTasks()
	if err != nil {
		return Task{}, err
	}

	if task.ID == "" {
		task.ID = m.GenerateID()
	}

	tasks[task.ID] = task

	if err := m.writeTasks(tasks); err != nil {
		return Task{}, err
	}

	return task, nil
}

func (m *Manager) ChnageStatus(id string) (Task, error) {
	tasks, err := m.getTasks()
	if err != nil {
		return Task{}, err
	}

	task, found := tasks[id]
	if !found {
		return Task{}, fmt.Errorf("task with ID %s not found", id)
	}

	task.Done = !task.Done
	tasks[id] = task

	if err := m.writeTasks(tasks); err != nil {
		return Task{}, err
	}

	return task, nil
}
