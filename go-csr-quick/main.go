package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type Task struct {
	ID    uint   `json:"id" gorm:"primaryKey"`
	Title string `json:"title" gorm:"type:text;not null"`
	Done  bool   `json:"done" gorm:"not null;default:false"`
}

// Repository (ORM)
type TaskRepo struct{ db *gorm.DB }

func NewTaskRepo(db *gorm.DB) *TaskRepo { return &TaskRepo{db: db} }

func (r *TaskRepo) Init() error {
	return r.db.AutoMigrate(&Task{})
}

func (r *TaskRepo) Create(title string) (Task, error) {
	t := Task{Title: title, Done: false}
	if err := r.db.Create(&t).Error; err != nil {
		return Task{}, err
	}
	return t, nil
}

func (r *TaskRepo) List() ([]Task, error) {
	var out []Task
	if err := r.db.Order("id ASC").Find(&out).Error; err != nil {
		return nil, err
	}
	return out, nil
}

func (r *TaskRepo) MarkDone(id uint) (Task, error) {
	var t Task
	if err := r.db.First(&t, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Task{}, fmt.Errorf("task not found")
		}
		return Task{}, err
	}

	t.Done = true
	if err := r.db.Save(&t).Error; err != nil {
		return Task{}, err
	}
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

func (s *TaskService) MarkDone(id uint) (Task, error) { return s.repo.MarkDone(id) }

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
	id64, err := strconv.ParseUint(parts[1], 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	id := uint(id64)
	t, err := c.service.MarkDone(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	_ = json.NewEncoder(w).Encode(t)
}

func main() {
	db, err := gorm.Open(sqlite.Open("tasks.db"), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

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
