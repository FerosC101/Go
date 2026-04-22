package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	_ "modernc.org/sqlite"
)

type Task struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// Repository (DB)
type TaskRepo struct{ db *sql.DB }

func NewTaskRepo(db *sql.DB) *TaskRepo { return &TaskRepo{db: db} }

func (r *TaskRepo) Init() error {
	_, err := r.db.Exec(`
		CREATE TABLE IF NOT EXISTS tasks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			done INTEGER NOT NULL DEFAULT 0
		);
	`)
	return err
}

func (r *TaskRepo) Create(title string) (Task, error) {
	res, err := r.db.Exec(`INSERT INTO tasks(title, done) VALUES(?, 0)`, title)
	if err != nil {
		return Task{}, err
	}
	id, _ := res.LastInsertId()
	return Task{ID: id, Title: title, Done: false}, nil
}

func (r *TaskRepo) List() ([]Task, error) {
	rows, err := r.db.Query(`SELECT id, title, done FROM tasks ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Task, 0)
	for rows.Next() {
		var t Task
		var doneInt int
		if err := rows.Scan(&t.ID, &t.Title, &doneInt); err != nil {
			return nil, err
		}
		t.Done = doneInt == 1
		out = append(out, t)
	}
	return out, nil
}

func (r *TaskRepo) MarkDone(id int64) (Task, error) {
	res, err := r.db.Exec(`UPDATE tasks SET done = 1 WHERE id = ?`, id)
	if err != nil {
		return Task{}, err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return Task{}, fmt.Errorf("task not found")
	}

	var t Task
	var doneInt int
	err = r.db.QueryRow(`SELECT id, title, done FROM tasks WHERE id = ?`, id).Scan(&t.ID, &t.Title, &doneInt)
	if err != nil {
		return Task{}, err
	}
	t.Done = doneInt == 1
	return t, nil
}

// Service
type TaskService struct{ repo *TaskRepo }

func NewTaskService(repo *TaskRepo) *TaskService { return &TaskService{repo: repo} }

func (s *TaskService) Create(title string) (Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Task{}, fmt.Errorf("title is required")
	}
	return s.repo.Create(title)
}

func (s *TaskService) List() ([]Task, error) { return s.repo.List() }

func (s *TaskService) MarkDone(id int64) (Task, error) { return s.repo.MarkDone(id) }

// Controller
type TaskController struct{ service *TaskService }

func NewTaskController(service *TaskService) *TaskController {
	return &TaskController{service: service}
}

func (c *TaskController) Tasks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		items, err := c.service.List()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(items)
	case http.MethodPost:
		var body struct {
			Title string `json:"title"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		t, err := c.service.Create(body.Title)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(t)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (c *TaskController) MarkDone(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 3 || parts[0] != "tasks" || parts[2] != "done" {
		http.NotFound(w, r)
		return
	}
	id, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	t, err := c.service.MarkDone(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	_ = json.NewEncoder(w).Encode(t)
}

func main() {
	db, err := sql.Open("sqlite", "tasks.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	repo := NewTaskRepo(db)
	if err := repo.Init(); err != nil {
		log.Fatal(err)
	}

	service := NewTaskService(repo)
	controller := NewTaskController(service)

	mux := http.NewServeMux()
	mux.HandleFunc("/tasks", controller.Tasks)
	mux.HandleFunc("/tasks/", controller.MarkDone)
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })

	log.Println("db CSR practice server on :8083")
	log.Fatal(http.ListenAndServe(":8083", mux))
}
