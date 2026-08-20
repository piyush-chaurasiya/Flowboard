package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRegisterAndCreateTask(t *testing.T) {
	s := &server{users: map[string]user{}, emails: map[string]string{}, tasks: map[string]task{}, sessions: map[string]string{}}
	register := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(`{"name":"Asha","email":"asha@example.com","password":"safe-pass-123"}`))
	response := httptest.NewRecorder()
	s.register(response, register)
	if response.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d", response.Code, http.StatusCreated)
	}
	var id string
	for _, u := range s.users {
		id = u.ID
	}
	create := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", strings.NewReader(`{"title":"Ship API","priority":"high"}`))
	response = httptest.NewRecorder()
	s.createTask(response, create, id)
	if response.Code != http.StatusCreated {
		t.Fatalf("task status = %d, want %d", response.Code, http.StatusCreated)
	}
	if len(s.tasks) != 1 {
		t.Fatalf("tasks = %d, want 1", len(s.tasks))
	}
}

func TestTaskValidation(t *testing.T) {
	if validateTask(taskInput{Title: "", Priority: "urgent"}) == nil {
		t.Fatal("expected invalid task error")
	}
}
