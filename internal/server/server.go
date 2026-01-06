package server

import (
	"context"
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/nikac90/devops-logbook/internal/agent"
)

type Server struct {
	agent *agent.Agent
	tmpl  *template.Template
	db    *sql.DB
}

func New(a *agent.Agent) *Server {
	return &Server{
		agent: a,
		db:    nil, // Will be opened in Start
	}
}

func (s *Server) Start(addr string) error {
	// Parse templates
	var err error
	s.tmpl, err = template.ParseGlob("web/templates/*.html")
	if err != nil {
		return fmt.Errorf("failed to parse templates: %w", err)
	}

	// Open DB (Shared with Task MCP)
	// We use Read-Only mode to avoid locking conflicts with the MCP server usually,
	// but SQLite WAL mode is better. For now simple open.
	s.db, err = sql.Open("sqlite3", "./tasks.db")
	if err != nil {
		return fmt.Errorf("failed to open db: %w", err)
	}
	defer s.db.Close() // This defer will run when Start returns (server close), effectively never or on error.

	mux := http.NewServeMux()

	// Static files
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	// Debug loaded templates
	for _, t := range s.tmpl.Templates() {
		log.Printf("Loaded template: %s", t.Name())
	}

	// Routes
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/chat", s.handleChat)
	mux.HandleFunc("/tasks", s.handleTasks)

	log.Printf("Starting server on %s", addr)
	return http.ListenAndServe(addr, mux)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	// We execute "layout.html" which acts as the skeleton.
	// It invokes {{template "content" .}}, which is defined in index.html.
	if err := s.tmpl.ExecuteTemplate(w, "layout.html", nil); err != nil {
		log.Printf("Template execution error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

type ChatMessage struct {
	User    bool
	Content string
	Time    string
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userMsg := r.FormValue("message")
	if userMsg == "" {
		return // Do nothing for empty message
	}

	// 1. Render User Message (immediately returned? or appended?)
	// For HTMX, we usually return the new HTML to append.
	// We'll return both the user message and then the loading indicator,
	// but standard HTMX waits for the response.
	// Let's simplified: We return the user message and the agent response together for now.

	// Run Agent
	// Triggering a custom event header for HTMX to update tasks?
	// w.Header().Set("HX-Trigger", "tasksUpdated")
	// Ideally we tell the sidebar to refresh.
	w.Header().Set("HX-Trigger", "tasksUpdated")

	ctx := context.Background()
	resp, err := s.agent.Run(ctx, userMsg)
	if err != nil {
		resp = fmt.Sprintf("Error: %v", err)
	}

	// Data for template
	data := struct {
		UserMsg  ChatMessage
		AgentMsg ChatMessage
	}{
		UserMsg: ChatMessage{
			User:    true,
			Content: userMsg,
			Time:    time.Now().Format("15:04"),
		},
		AgentMsg: ChatMessage{
			User:    false,
			Content: resp,
			Time:    time.Now().Format("15:04"),
		},
	}

	if err := s.tmpl.ExecuteTemplate(w, "message_pair", data); err != nil {
		log.Printf("Template error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

type Task struct {
	ID          int
	Description string
	Status      string
}

func (s *Server) handleTasks(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query("SELECT id, description, status FROM tasks ORDER BY id DESC")
	if err != nil {
		// If DB doesn't exist yet (no tasks added), just return empty
		// or log error.
		log.Printf("Failed to query tasks: %v", err)
		return
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Description, &t.Status); err != nil {
			continue
		}
		tasks = append(tasks, t)
	}

	if err := s.tmpl.ExecuteTemplate(w, "task_list", tasks); err != nil {
		log.Printf("Template error: %v", err)
	}
}
