# DevOps Logbook
> An AI-powered interactive logbook with a chat agent for task management and troubleshooting.

## 🛠 Tech Stack
-   **Runtime:** Go 1.23
-   **Framework:** Standard Lib (`net/http`) + LangChainGo
-   **Database:** SQLite
-   **Tools:** Docker, Node.js (Filesystem MCP), HTMX, TailwindCSS

## ✨ Key Features
-   **🤖 AI Agent:** Integrated Gemini 1.5 Pro agent using LangChainGo.
-   **📋 Task Management:** Create, list, and complete tasks via natural language (MCP Tool).
-   **📂 Filesystem Access:** Agent can safely read logs and files from the host server (Node.js MCP).
-   **⚡ Interactive UI:** Real-time chat and task board updates using HTMX & Tailwind CSS.

## 🚀 Getting Started
### Prerequisites
-   Go 1.23+
-   Docker (optional, for containerized run)
-   Node.js 18+ (if running locally without Docker)

### Setup
1.  Clone the repository:
    ```bash
    git clone https://github.com/markonikolic/devops-logbook.git
    cd devops-logbook
    ```
2.  Set your environment variables (see below).
3.  Run with Docker:
    ```bash
    docker-compose up --build
    ```
    Or run locally:
    ```bash
    # Install dependencies
    go mod download
    # Run server
    GEMINI_API_KEY=your_key go run cmd/server/main.go
    ```

## � How to Use
### Chat with the Agent
The agent understands natural language and can use tools to help you.

**Examples:**
- **Add a Task:** "Add a task to check server logs tomorrow."
-   *The agent uses the `add_task` tool to save this to SQLite.*
- **List Tasks:** "What needs to be done?"
-   *The agent uses `list_tasks` and shows you the list.*
- **Complete Task:** "Mark task 1 as done."
- **Filesystem:** "Read the contents of .env.example."

## �📡 API Reference
**Base URL:** `http://localhost:8080`

| Endpoint | Method | Description |
| :--- | :--- | :--- |
| `/chat` | POST | Send a message to the Agent. Returns HTML chat bubble. |
| `/tasks` | GET | Fetch the list of tasks. Returns HTML table rows. |

## 🔑 Environment Variables
| Variable | Description | Default |
| :--- | :--- | :--- |
| `GEMINI_API_KEY` | **Required**. Google Gemini API Key for the Agent. | - |
| `PORT` | Web Server Port | `8080` |

## 📊 Database Schema
```mermaid
erDiagram
    tasks {
        INTEGER id PK
        TEXT description
        TEXT status "pending | completed"
    }
```
