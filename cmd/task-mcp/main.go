package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	_ "github.com/mattn/go-sqlite3"
)

// Task represents a task in the logbook.
type Task struct {
	ID          int    `json:"id"`
	Description string `json:"description"`
	Status      string `json:"status"` // "pending" or "completed"
}

func main() {
	dbPath := flag.String("db", "tasks.db", "Path to SQLite database")
	flag.Parse()

	// Initialize SQLite DB
	db, err := sql.Open("sqlite3", *dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	if err := initDB(db); err != nil {
		log.Fatalf("Failed to initialize database schema: %v", err)
	}

	// Create MCP Server
	s := server.NewMCPServer(
		"Task Manager",
		"1.0.0",
	)

	// Tool: add_task
	s.AddTool(mcp.NewTool("add_task",
		mcp.WithDescription("Add a new task to the logbook"),
		mcp.WithString("description", mcp.Required(), mcp.Description("The content of the task")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		desc := request.GetString("description", "")
		if desc == "" {
			return mcp.NewToolResultError("description must be a string and not empty"), nil
		}

		res, err := db.Exec("INSERT INTO tasks (description, status) VALUES (?, 'pending')", desc)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to insert task: %v", err)), nil
		}

		id, _ := res.LastInsertId()
		return mcp.NewToolResultText(fmt.Sprintf("Task added with ID: %d", id)), nil
	})

	// Tool: list_tasks
	s.AddTool(mcp.NewTool("list_tasks",
		mcp.WithDescription("List all tasks in the logbook"),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		rows, err := db.Query("SELECT id, description, status FROM tasks")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to query tasks: %v", err)), nil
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

		jsonData, _ := json.MarshalIndent(tasks, "", "  ")
		return mcp.NewToolResultText(string(jsonData)), nil
	})

	// Tool: complete_task
	s.AddTool(mcp.NewTool("complete_task",
		mcp.WithDescription("Mark a task as completed"),
		mcp.WithNumber("id", mcp.Required(), mcp.Description("The ID of the task to complete")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id, err := request.RequireInt("id")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Invalid ID: %v", err)), nil
		}

		res, err := db.Exec("UPDATE tasks SET status = 'completed' WHERE id = ?", id)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to update task: %v", err)), nil
		}

		affected, _ := res.RowsAffected()
		if affected == 0 {
			return mcp.NewToolResultError(fmt.Sprintf("Task with ID %d not found", id)), nil
		}

		return mcp.NewToolResultText(fmt.Sprintf("Task %d marked as completed", id)), nil
	})

	// Run generic server over Stdio
	if err := server.ServeStdio(s); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
	}
}

func initDB(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS tasks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		description TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'pending'
	);
	`
	_, err := db.Exec(query)
	return err
}
