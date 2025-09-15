# Project Structure

This document describes the organization of the Storyblok Go HTMX project.

## Directory Layout

```
storyblok-go-htmx/
├── cmd/
│   └── server/           # Application entry points
│       └── main.go       # Main application entry point
├── internal/             # Private application code
│   ├── config/          # Configuration management
│   ├── handlers/        # HTTP request handlers
│   ├── models/          # Data models and structs
│   └── services/        # Business logic and services
├── pkg/                 # Public library code (reusable)
├── web/                 # Web assets
│   ├── static/         # Static files (CSS, JS, images)
│   └── templates/      # HTML templates
├── scripts/            # Build and deployment scripts
├── docs/               # Documentation
├── Makefile           # Development tasks
├── go.mod             # Go module definition
└── README.md          # Project overview
```

## Package Organization

### `/cmd/server`
Contains the main application entry point. This follows Go conventions for executable programs.

### `/internal`
Private application code that cannot be imported by external projects:
- `config/`: Configuration loading and management
- `handlers/`: HTTP request handlers and routing logic
- `models/`: Data structures, DTOs, and domain models
- `services/`: Business logic, external API clients, and core services

### `/pkg`
Public library code that could be imported by external projects (if any).

### `/web`
Web-related assets:
- `static/`: CSS, JavaScript, images, and other static files
- `templates/`: HTML templates for server-side rendering

### `/scripts`
Build, deployment, and utility scripts.

### `/docs`
Project documentation including architecture, API docs, and guides.

## Design Principles

- **Clean Architecture**: Clear separation of concerns
- **Go Best Practices**: Following standard Go project layout
- **Scalability**: Structure supports growth and maintenance
- **Testability**: Easy to test individual components
- **Docker-Ready**: Structured for containerization