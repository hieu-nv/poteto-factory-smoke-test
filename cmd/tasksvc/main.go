package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/hieu-nv/poteto-factory-smoke-test/internal/tasks"
)

const defaultStoreFile = ".tasksvc-store.json"

type createTaskRequest struct {
	Title string `json:"title"`
}

func newHandler(store *tasks.Store, storeFile string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/tasks", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, store.List())
		case http.MethodPost:
			var req createTaskRequest
			dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
			dec.DisallowUnknownFields()
			if err := dec.Decode(&req); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
				return
			}
			task, err := store.Create(req.Title)
			if errors.Is(err, tasks.ErrInvalidTitle) {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
			if storeFile != "" {
				if err := store.SaveFile(storeFile); err != nil {
					writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
					return
				}
			}
			writeJSON(w, http.StatusCreated, task)
		default:
			w.Header().Set("Allow", "GET, POST")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	return mux
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: tasksvc <serve|list|add> [flags]")
		return 2
	}
	cmd := args[0]
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)

	switch cmd {
	case "serve":
		addr := fs.String("addr", ":8080", "HTTP listen address")
		storeFile := fs.String("store-file", defaultStoreFile, "JSON store file path")
		if err := fs.Parse(args[1:]); err != nil {
			return 2
		}
		store, err := tasks.LoadFile(*storeFile)
		if err != nil {
			fmt.Fprintf(stderr, "load store: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "listening on %s\n", *addr)
		if err := http.ListenAndServe(*addr, newHandler(store, *storeFile)); err != nil {
			fmt.Fprintf(stderr, "serve: %v\n", err)
			return 1
		}
		return 0
	case "list":
		storeFile := fs.String("store-file", defaultStoreFile, "JSON store file path")
		if err := fs.Parse(args[1:]); err != nil {
			return 2
		}
		store, err := tasks.LoadFile(*storeFile)
		if err != nil {
			fmt.Fprintf(stderr, "load store: %v\n", err)
			return 1
		}
		if err := json.NewEncoder(stdout).Encode(store.List()); err != nil {
			fmt.Fprintf(stderr, "encode tasks: %v\n", err)
			return 1
		}
		return 0
	case "add":
		title := fs.String("title", "", "task title")
		storeFile := fs.String("store-file", defaultStoreFile, "JSON store file path")
		if err := fs.Parse(args[1:]); err != nil {
			return 2
		}
		if strings.TrimSpace(*title) == "" {
			fmt.Fprintln(stderr, "add: --title is required")
			return 2
		}
		store, err := tasks.LoadFile(*storeFile)
		if err != nil {
			fmt.Fprintf(stderr, "load store: %v\n", err)
			return 1
		}
		task, err := store.Create(*title)
		if err != nil {
			fmt.Fprintf(stderr, "create task: %v\n", err)
			return 1
		}
		if err := store.SaveFile(*storeFile); err != nil {
			fmt.Fprintf(stderr, "save store: %v\n", err)
			return 1
		}
		if err := json.NewEncoder(stdout).Encode(task); err != nil {
			fmt.Fprintf(stderr, "encode task: %v\n", err)
			return 1
		}
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command %q: expected serve, list, or add\n", cmd)
		return 2
	}
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
