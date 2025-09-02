# TODO-App CLI

Welcome to my first serious Go project\! This is a simple, yet robust, command-line interface (CLI) application for managing your to-do list. It was a journey of learning, strongly influenced by official Go documentation, best practices, and the incredible `cobra` CLI library.

### Why I Built This

As a newcomer to Go, I wanted a project that would force me to learn core concepts beyond the basics. This CLI app was the perfect challenge to dive deep into:

- **Project Structure:** Understanding Go's idiomatic project layout (`/cmd`, `/internal`, `/pkg`).
- **Dependency Injection:** Building a loosely-coupled application that doesn't depend on specific implementations.
- **Interfaces:** Leveraging interfaces to enable a seamless fallback mechanism from a database to a local file.
- **Robust CLI Development:** Using the powerful `cobra` framework to create a user-friendly and well-documented command-line tool.
- **Cross-Platform Compilation:** Setting up a professional-grade build process to compile the application for different operating systems.

This project is a testament to the "learning by doing" philosophy, and I'm proud of the clean, modular architecture that resulted from it.

### Features

The app provides a complete set of commands to manage your tasks.

- `add`: Add a new task with a title and optional priority.
- `list`: List all active tasks. Use `--all` to show deleted tasks.
- `done`: Mark a task as completed using its ID.
- `delete`: "Soft-delete" a task by moving it to the trash.
- `undo`: Restore a deleted task from the trash.
- `version`: Display the application's build version and timestamp.

The application also features a robust **storage fallback mechanism**. It first attempts to connect to a SQLite database. If that fails (e.g., due to file permission issues), it automatically falls back to storing data in a local JSON file, ensuring the app is always functional.

---

## Getting Started

### Prerequisites

You need to have Go installed on your system.

- [Download Go](https://go.dev/dl/)

### Running the App

The easiest way to run the app is with the `go run` command.

```bash
# Add a new task
go run main.go add --title "Buy groceries" --p 3

# List all tasks
go run main.go list

# Mark a task as done (replace 1 with the task's ID)
go run main.go done --id 1
```

You can use the built-in help for more information on any command:

```bash
# Get help for the 'add' command
go run main.go add --help
```

### Compiling and Installing

For a production-ready binary that you can run from anywhere, you can compile the app.

1.  **Clone the repository:**

    ```bash
    git clone https://github.com/yourusername/todo-app.git
    cd todo-app
    ```

2.  **Run the `build.sh` script:**
    This script will compile the application for Linux, macOS, and Windows, injecting the Git commit hash and build time directly into the binary. The final executables will be placed in the `./bin` directory.

    ```bash
    # Make the script executable
    chmod +x build.sh

    # Run the build script
    ./build.sh
    ```

3.  **Use the binary:**
    After compiling, you can find the executable file in the `./bin` directory. You can place this file anywhere in your system's `PATH` to use it from any terminal.

    ```bash
    # Example for Linux/macOS
    ./bin/todo-app-linux-amd64 add --title "Compile the project"
    ```

### Project Structure

This project follows a standard Go project layout, which was a core learning goal.

```
.
├── cmd/             # CLI commands (using Cobra)
│   ├── add.go
│   ├── delete.go
│   ├── done.go
│   ├── list.go
│   ├── root.go
│   ├── undo.go
│   └── version.go
├── internal/        # Private, internal code
│   ├── models/      # Data structures (Task)
│   ├── services/    # Business logic (TaskService)
├── storage/         # Storage layer, defined by interfaces
│   ├── file_storage.go
│   ├── sqlite_storage.go
│   ├── storage.go   # The key interface!
└── main.go          # The application's entry point
```

This modular approach ensures that the business logic (`services`) is completely decoupled from the data storage mechanism (`storage`), making it easy to swap implementations without breaking the application.
