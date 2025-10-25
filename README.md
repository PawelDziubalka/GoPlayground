# 🐹 Go Learning Playground

An interactive, Docker-containerized web application for learning and practicing Go programming. Features 20 core Go concepts with editable, executable code examples running in a beautiful web interface powered by Monaco Editor.

## ✨ Features

- **20 Core Go Concepts**: From basics to advanced topics including concurrency, interfaces, and more
- **Interactive Code Editor**: Monaco Editor (VS Code's editor) with full Go syntax highlighting
- **Live Code Execution**: Run and modify code examples directly in the browser
- **Modern UI**: Clean, responsive design with dark theme
- **Category Filtering**: Organize examples by Basics, Types, Concurrency, Collections, etc.
- **Safe Execution**: Sandboxed code execution with 5-second timeout
- **Zero Installation**: Everything runs in Docker

## 📚 Topics Covered

### Basics
- Hello World
- Variables & Constants
- Functions & Multiple Returns

### Types
- Structs & Methods
- Interfaces
- Pointers
- Type Assertions

### Concurrency
- Goroutines
- Channels
- Select Statement
- WaitGroups
- Mutexes

### Collections
- Slices & Append
- Maps
- Range Iteration

### Control Flow
- Defer
- Panic & Recover
- Error Handling

### Advanced
- Closures
- Context Package

## 🚀 Quick Start

### Using Docker Compose (Recommended)

```bash
# Clone or download this repository
cd GoPlayground

# Build and run
docker-compose up -d

# Open your browser
open http://localhost:8080
```

### Using Docker

```bash
# Build the image
docker build -t go-playground .

# Run the container
docker run -d -p 8080:8080 --name go-playground go-playground

# Open your browser
open http://localhost:8080
```

### Stop the Application

```bash
# With Docker Compose
docker-compose down

# With Docker
docker stop go-playground
docker rm go-playground
```

## 🏗️ Architecture

```
├── main.go                 # HTTP server and API routes
├── features/
│   └── catalog.go         # Feature catalog with 20 Go examples
├── executor/
│   └── runner.go          # Code execution engine
├── frontend/
│   ├── index.html         # Web interface
│   ├── styles.css         # Styling
│   └── app.js             # Frontend logic
├── Dockerfile             # Multi-stage Docker build
└── docker-compose.yml     # Docker Compose configuration
```

## 🔧 API Documentation

### GET `/api/features`

Returns the catalog of all Go features.

**Response:**
```json
[
  {
    "id": "goroutines",
    "title": "Goroutines",
    "description": "Goroutines are lightweight threads...",
    "category": "Concurrency",
    "code": "package main\n\nimport \"fmt\"\n..."
  }
]
```

### POST `/api/execute`

Executes Go code and returns the output.

**Request:**
```json
{
  "code": "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Hello\")\n}"
}
```

**Response:**
```json
{
  "output": "Hello\n",
  "error": ""
}
```

### GET `/health`

Health check endpoint for monitoring.

**Response:**
```json
{
  "status": "healthy"
}
```

## ⌨️ Keyboard Shortcuts

- **Ctrl/Cmd + Enter**: Run code
- **Ctrl/Cmd + R**: Reset code to original

## 🔒 Security Features

- **Isolated Execution**: Each code execution runs in a temporary directory
- **Timeout Protection**: 5-second execution timeout prevents infinite loops
- **No File System Access**: Code runs in isolated temp directories
- **Resource Limits**: Managed by Docker container constraints

## 🛠️ Development

### Project Structure

```
GoPlayground/
├── main.go              # Entry point
├── go.mod               # Go module definition
├── features/            # Feature catalog package
├── executor/            # Code execution package
├── frontend/            # Static web assets
├── Dockerfile           # Container definition
├── docker-compose.yml   # Orchestration config
└── README.md           # This file
```

### Building Locally

```bash
# Build the Go binary
go build -o goplayground main.go

# Run locally (requires Go installed)
./goplayground

# Visit http://localhost:8080
```

### Adding New Features

Edit `features/catalog.go` and add a new `Feature` struct:

```go
{
    ID:          "your-feature",
    Title:       "Your Feature Title",
    Description: "Description of what this demonstrates",
    Category:    "Basics", // or Types, Concurrency, etc.
    Code: `package main

import "fmt"

func main() {
    // Your example code
}`,
}
```

## 📋 Requirements

- **Docker**: 20.10 or higher
- **Docker Compose**: 1.29 or higher (optional)

No Go installation required on the host machine!

## 🐛 Troubleshooting

**Port already in use:**
```bash
# Use a different port
docker run -d -p 3000:8080 --name go-playground go-playground
```

**Container won't start:**
```bash
# Check logs
docker logs go-playground

# Or with compose
docker-compose logs
```

**Code execution timeout:**
The default timeout is 5 seconds. If you need longer execution times, modify the timeout in `executor/runner.go`.

## 📝 License

This project is open source and available for educational purposes.

## 🤝 Contributing

Contributions are welcome! Feel free to:
- Add more Go features and examples
- Improve the UI/UX
- Enhance security features
- Fix bugs

## 🌟 Acknowledgments

- Built with [Go](https://golang.org/)
- Powered by [Monaco Editor](https://microsoft.github.io/monaco-editor/)
- Uses the latest Go 1.23

---

**Happy Learning! 🎉**



