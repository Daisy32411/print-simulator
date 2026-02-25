🚀 Print Simulator — Typing Practice for Programmers

Print Simulator is a web-based typing trainer designed specifically for programmers. Unlike generic typing tutors, this application lets you practice typing real code from various programming languages with syntax highlighting and real-time statistics.
✨ Features

    🖥️ Language-specific trainers for C, C++, Go, and Python
    📊 Real-time statistics: speed (chars/min), accuracy, errors, time
    🎨 Code syntax highlighting
    🔄 Visual progress tracking with auto‑scrolling text
    🔮 Next character hints
    🌙 Dark theme inspired by code editors

🛠 Tech Stack

    Backend: Go 1.25+, httprouter
    Logging: slog with custom pretty handler (colored console output + file logging)
    Frontend: Vanilla HTML, CSS, JavaScript (self‑contained files, no frameworks)


📁 Directory Structure Description

    cmd/ – Contains the application entry point.
    main.go initializes the server, sets up routes, configures the logger, applies middleware, and handles graceful shutdown.

    internal/ – Private application code, not meant for external use.

        handlers/ – HTTP request handlers for each language (cpp_handler.go, go_handler.go, c_handler.go, python_handler.go) and the main page (page_handler.go). They read the corresponding HTML files and serve them as responses.

        logger/ – Custom logging package (logger.go) providing colored console output, file logging, and HTTP middleware that logs each request with method, path, status, and duration.

        public/html/ – Self‑contained HTML files (start_page.html, cpp.html, go.html, c.html, python.html) with embedded CSS and JavaScript. No external dependencies.

    logs/ – Directory where application log files (e.g., app.log) are stored when file logging is enabled.

    go.mod / go.sum – Go module files defining dependencies and their checksums.

🚀 Getting Started
```
  git clone https://github.com/yourusername/print-simulator.git
  cd print-simulator
  go mod download
  mkdir -p logs
  go run cmd/main.go
```
Open your browser at http://localhost:7777.
