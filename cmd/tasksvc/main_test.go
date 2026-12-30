package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hieu-nv/poteto-factory-smoke-test/internal/tasks"
)

func TestHTTPHandlers(t *testing.T) {
	storePath := filepath.Join(t.TempDir(), "tasks.json")
	store := tasks.NewStore()
	srv := httptest.NewServer(newHandler(store, storePath))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/healthz")
	if err != nil {
		t.Fatalf("GET /healthz: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /healthz status = %d, want 200", resp.StatusCode)
	}

	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/healthz", nil)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST /healthz: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("POST /healthz status = %d, want 405", resp.StatusCode)
	}

	resp, err = http.Post(srv.URL+"/tasks", "application/json", strings.NewReader(`{"title":""}`))
	if err != nil {
		t.Fatalf("POST /tasks empty: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("POST /tasks empty status = %d, want 400", resp.StatusCode)
	}

	resp, err = http.Post(srv.URL+"/tasks", "application/json", strings.NewReader(`{invalid`))
	if err != nil {
		t.Fatalf("POST /tasks bad json: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("POST /tasks bad json status = %d, want 400", resp.StatusCode)
	}

	resp, err = http.Post(srv.URL+"/tasks", "application/json", strings.NewReader(`{"title":"Check HTTP"}`))
	if err != nil {
		t.Fatalf("POST /tasks valid: %v", err)
	}
	var created tasks.Task
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		resp.Body.Close()
		t.Fatalf("decode created: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated || created.ID != "task-0001" || created.Title != "Check HTTP" {
		t.Fatalf("POST /tasks valid = (%d, %+v)", resp.StatusCode, created)
	}

	resp, err = http.Get(srv.URL + "/tasks")
	if err != nil {
		t.Fatalf("GET /tasks: %v", err)
	}
	var listed []tasks.Task
	if err := json.NewDecoder(resp.Body).Decode(&listed); err != nil {
		resp.Body.Close()
		t.Fatalf("decode list: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || len(listed) != 1 || listed[0].ID != "task-0001" {
		t.Fatalf("GET /tasks = (%d, %+v)", resp.StatusCode, listed)
	}

	req, _ = http.NewRequest(http.MethodDelete, srv.URL+"/tasks", nil)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("DELETE /tasks: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("DELETE /tasks status = %d, want 405", resp.StatusCode)
	}

	reloaded, err := tasks.LoadFile(storePath)
	if err != nil || len(reloaded.List()) != 1 {
		t.Fatalf("LoadFile persisted = (%+v, %v)", reloaded, err)
	}
}

func TestCLIAddAndList(t *testing.T) {
	storePath := filepath.Join(t.TempDir(), "cli.json")

	var stdout, stderr bytes.Buffer
	if code := run([]string{"add", "--title", "First CLI task", "--store-file", storePath}, &stdout, &stderr); code != 0 {
		t.Fatalf("add exit = %d stderr=%s", code, stderr.String())
	}
	var added tasks.Task
	if err := json.Unmarshal(stdout.Bytes(), &added); err != nil {
		t.Fatalf("decode add output: %v", err)
	}
	if added.ID != "task-0001" || added.Title != "First CLI task" {
		t.Fatalf("unexpected added task: %+v", added)
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"list", "--store-file", storePath}, &stdout, &stderr); code != 0 {
		t.Fatalf("list exit = %d stderr=%s", code, stderr.String())
	}
	var items []tasks.Task
	if err := json.Unmarshal(stdout.Bytes(), &items); err != nil {
		t.Fatalf("decode list output: %v", err)
	}
	if len(items) != 1 || items[0].ID != "task-0001" {
		t.Fatalf("unexpected list output: %+v", items)
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"add", "--store-file", storePath}, &stdout, &stderr); code != 2 {
		t.Fatalf("missing title exit = %d, want 2", code)
	}
}
