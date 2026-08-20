package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

type user struct {
	ID           string
	Name         string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
}

type task struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Details   string    `json:"details"`
	Status    string    `json:"status"`
	Priority  string    `json:"priority"`
	OwnerID   string    `json:"ownerId"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type credentials struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type taskInput struct {
	Title    string `json:"title"`
	Details  string `json:"details"`
	Status   string `json:"status"`
	Priority string `json:"priority"`
}

type server struct {
	mu       sync.RWMutex
	users    map[string]user
	emails   map[string]string
	tasks    map[string]task
	sessions map[string]string
}

func main() {
	s := &server{
		users: map[string]user{}, emails: map[string]string{}, tasks: map[string]task{}, sessions: map[string]string{},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", s.home)
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("POST /api/v1/auth/register", s.register)
	mux.HandleFunc("POST /api/v1/auth/login", s.login)
	mux.HandleFunc("GET /api/v1/tasks", s.authorized(s.listTasks))
	mux.HandleFunc("POST /api/v1/tasks", s.authorized(s.createTask))
	mux.HandleFunc("GET /api/v1/tasks/{id}", s.authorized(s.getTask))
	mux.HandleFunc("PATCH /api/v1/tasks/{id}", s.authorized(s.updateTask))
	mux.HandleFunc("DELETE /api/v1/tasks/{id}", s.authorized(s.deleteTask))

	log.Println("Flowboard API listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", logging(mux)))
}

func (s *server) health(w http.ResponseWriter, _ *http.Request) {
	respond(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *server) home(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/index.html")
}

func (s *server) register(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if err := decode(r, &in); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	in.Name, in.Email = strings.TrimSpace(in.Name), strings.ToLower(strings.TrimSpace(in.Email))
	if in.Name == "" || !strings.Contains(in.Email, "@") || len(in.Password) < 8 {
		fail(w, http.StatusBadRequest, "name, valid email, and password of at least 8 characters are required")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.emails[in.Email]; exists {
		fail(w, http.StatusConflict, "email already registered")
		return
	}
	id := randomID()
	u := user{ID: id, Name: in.Name, Email: in.Email, PasswordHash: hashPassword(in.Password), CreatedAt: time.Now().UTC()}
	s.users[id], s.emails[u.Email] = u, id
	respond(w, http.StatusCreated, map[string]any{"user": publicUser(u), "token": s.newSession(id)})
}

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if err := decode(r, &in); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	id, found := s.emails[strings.ToLower(strings.TrimSpace(in.Email))]
	u := s.users[id]
	if !found || u.PasswordHash != hashPassword(in.Password) {
		fail(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	respond(w, http.StatusOK, map[string]any{"user": publicUser(u), "token": s.newSession(id)})
}

func (s *server) listTasks(w http.ResponseWriter, r *http.Request, userID string) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]task, 0)
	for _, t := range s.tasks {
		if t.OwnerID == userID {
			items = append(items, t)
		}
	}
	respond(w, http.StatusOK, map[string]any{"tasks": items, "count": len(items)})
}

func (s *server) createTask(w http.ResponseWriter, r *http.Request, userID string) {
	var in taskInput
	if err := decode(r, &in); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateTask(in); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	now := time.Now().UTC()
	t := task{ID: randomID(), Title: strings.TrimSpace(in.Title), Details: strings.TrimSpace(in.Details), Status: defaultValue(in.Status, "todo"), Priority: defaultValue(in.Priority, "medium"), OwnerID: userID, CreatedAt: now, UpdatedAt: now}
	s.mu.Lock()
	s.tasks[t.ID] = t
	s.mu.Unlock()
	respond(w, http.StatusCreated, t)
}

func (s *server) getTask(w http.ResponseWriter, r *http.Request, userID string) {
	s.withTask(w, r, userID, func(t task) { respond(w, http.StatusOK, t) })
}

func (s *server) updateTask(w http.ResponseWriter, r *http.Request, userID string) {
	var in taskInput
	if err := decode(r, &in); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	id := r.PathValue("id")
	t, ok := s.tasks[id]
	if !ok || t.OwnerID != userID {
		fail(w, http.StatusNotFound, "task not found")
		return
	}
	if in.Title != "" {
		t.Title = strings.TrimSpace(in.Title)
	}
	if in.Details != "" {
		t.Details = strings.TrimSpace(in.Details)
	}
	if in.Status != "" {
		if !valid(in.Status, "todo", "in_progress", "done") {
			fail(w, http.StatusBadRequest, "status must be todo, in_progress, or done")
			return
		}
		t.Status = in.Status
	}
	if in.Priority != "" {
		if !valid(in.Priority, "low", "medium", "high") {
			fail(w, http.StatusBadRequest, "priority must be low, medium, or high")
			return
		}
		t.Priority = in.Priority
	}
	t.UpdatedAt = time.Now().UTC()
	s.tasks[id] = t
	respond(w, http.StatusOK, t)
}

func (s *server) deleteTask(w http.ResponseWriter, r *http.Request, userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := r.PathValue("id")
	t, ok := s.tasks[id]
	if !ok || t.OwnerID != userID {
		fail(w, http.StatusNotFound, "task not found")
		return
	}
	delete(s.tasks, id)
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) authorized(next func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		s.mu.RLock()
		userID, ok := s.sessions[token]
		s.mu.RUnlock()
		if token == "" || !ok {
			fail(w, http.StatusUnauthorized, "missing or invalid bearer token")
			return
		}
		next(w, r, userID)
	}
}

func (s *server) withTask(w http.ResponseWriter, r *http.Request, userID string, found func(task)) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.tasks[r.PathValue("id")]
	if !ok || t.OwnerID != userID {
		fail(w, http.StatusNotFound, "task not found")
		return
	}
	found(t)
}
func (s *server) newSession(userID string) string {
	token := randomID()
	s.sessions[token] = userID
	return token
}
func decode(r *http.Request, target any) error {
	defer r.Body.Close()
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(target); err != nil {
		return errors.New("request body must be valid JSON")
	}
	return nil
}
func validateTask(in taskInput) error {
	if strings.TrimSpace(in.Title) == "" {
		return errors.New("title is required")
	}
	if in.Status != "" && !valid(in.Status, "todo", "in_progress", "done") {
		return errors.New("status must be todo, in_progress, or done")
	}
	if in.Priority != "" && !valid(in.Priority, "low", "medium", "high") {
		return errors.New("priority must be low, medium, or high")
	}
	return nil
}
func valid(value string, options ...string) bool {
	for _, option := range options {
		if value == option {
			return true
		}
	}
	return false
}
func defaultValue(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
func hashPassword(password string) string {
	value := sha256.Sum256([]byte(password))
	return hex.EncodeToString(value[:])
}
func randomID() string {
	bytes := make([]byte, 18)
	if _, err := rand.Read(bytes); err != nil {
		panic(err)
	}
	return hex.EncodeToString(bytes)
}
func publicUser(u user) map[string]any {
	return map[string]any{"id": u.ID, "name": u.Name, "email": u.Email, "createdAt": u.CreatedAt}
}
func respond(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
func fail(w http.ResponseWriter, status int, message string) {
	respond(w, status, map[string]string{"error": message})
}
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(started).Round(time.Millisecond))
	})
}
