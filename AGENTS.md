# Workflow Builder - Drag & Drop Visual Workflow Engine

## Project Overview

A visual workflow builder that combines ReactFlow for the frontend UI and Temporal for robust workflow execution. Users can create workflows by dragging and dropping predefined nodes, connecting them visually, and executing them as distributed workflows.

## Architecture

### Frontend (ReactFlow)
- **Visual Editor**: Drag-and-drop interface for workflow creation
- **Node Library**: Predefined input, process, and output nodes
- **Connection System**: Visual flow connections between nodes
- **Workflow Validation**: Real-time validation of workflow structure
- **Execution Dashboard**: Monitor running workflows and view results

### Backend (Golang + Temporal)
- **Workflow Engine**: Execute workflows as Temporal workflows using Go SDK
- **Activity Registry**: Map UI nodes to Temporal activities with Go implementations
- **State Management**: Track workflow execution state with Go structs
- **Error Handling**: Robust retry and failure handling with Go error patterns
- **Scalability**: Distributed execution across Go workers
- **Performance**: High-performance concurrent execution with goroutines

## Node Categories

### Input Nodes
- **File Input**: Read files from various sources
- **API Input**: Fetch data from REST/GraphQL APIs
- **Database Input**: Query databases (SQL/NoSQL)
- **Manual Input**: User-provided data entry
- **Schedule Input**: Time-based triggers

### Process Nodes
- **Transform**: Data transformation and mapping
- **Filter**: Conditional data filtering
- **Aggregate**: Data aggregation operations
- **Validation**: Data quality checks
- **HTTP Client**: Make HTTP/REST API calls with configurable methods, headers, and payloads
- **LLM Agent**: AI-powered processing using language models (OpenAI, Anthropic, local models)
- **AI/ML**: Machine learning model inference
- **Custom Script**: User-defined processing logic

### Output Nodes
- **File Output**: Write to files (CSV, JSON, etc.)
- **API Output**: Send data to external APIs
- **Database Output**: Insert/update database records
- **Email**: Send email notifications
- **Webhook**: HTTP callbacks

## Technical Stack

### Frontend
- **React**: UI framework
- **ReactFlow**: Visual workflow editor
- **TypeScript**: Type safety
- **Tailwind CSS**: Styling
- **Zustand**: State management
- **React Query**: API state management

### Backend
- **Go**: High-performance backend language
- **Temporal Go SDK**: Workflow orchestration
- **Gin/Fiber**: HTTP web framework
- **GORM**: ORM for database operations
- **PostgreSQL**: Metadata and workflow state storage
- **Redis**: Caching, session storage, and message queuing
- **Docker**: Containerization

## Core Features

### Workflow Designer
- Intuitive drag-and-drop interface
- Real-time workflow validation
- Node configuration panels
- Connection management
- Workflow versioning
- Template library

### Execution Engine
- Temporal workflow execution
- Parallel processing support
- Error handling and retries
- Progress tracking
- Resource management
- Scalable worker pools

### Monitoring & Observability
- Real-time execution monitoring
- Workflow history and logs
- Performance metrics
- Error tracking and alerts
- Resource utilization dashboards

## Implementation Phases

### Phase 1: Foundation
- [ ] Project setup and basic architecture
- [ ] ReactFlow integration and basic UI
- [ ] Temporal setup and basic workflow execution
- [ ] Core node types (input, process, output)
- [ ] Basic workflow validation

### Phase 2: Core Features
- [ ] Advanced node library
- [ ] Node configuration system
- [ ] Workflow persistence
- [ ] Execution monitoring
- [ ] Error handling and retries

### Phase 3: Advanced Features
- [ ] Workflow templates
- [ ] Advanced scheduling
- [ ] Performance optimization
- [ ] User management and permissions
- [ ] API integrations

### Phase 4: Production Ready
- [ ] Comprehensive testing
- [ ] Documentation
- [ ] Deployment automation
- [ ] Monitoring and alerting
- [ ] Security hardening

## Getting Started

### Prerequisites
- Go 1.21+
- Node.js 18+
- Docker and Docker Compose
- PostgreSQL 14+
- Redis 7+
- Temporal CLI (for development)

### Development Setup
```bash
# Clone repository
git clone <repository-url>
cd workflow-builder

# Install frontend dependencies
cd frontend && npm install

# Install Go dependencies
cd ../backend && go mod tidy

# Start development services (PostgreSQL, Redis, Temporal)
docker-compose up -d

# Run Temporal server (if not using Docker)
temporal server start-dev

# Run Go backend
cd backend && go run cmd/server/main.go

# Run frontend development server
cd frontend && npm run dev
```

## Detailed Node Specifications

### HTTP Client Node
**Purpose**: Make HTTP requests to external APIs and services

**Configuration Options**:
- **Method**: GET, POST, PUT, DELETE, PATCH
- **URL**: Target endpoint (supports templating)
- **Headers**: Custom headers (Authorization, Content-Type, etc.)
- **Body**: Request payload (JSON, form-data, raw)
- **Timeout**: Request timeout duration
- **Retry Policy**: Retry attempts and backoff strategy
- **Authentication**: Bearer token, Basic auth, API key

**Input**: Request data and parameters
**Output**: HTTP response (status, headers, body)

**Go Implementation**:
```go
type HTTPClientActivity struct {
    Method  string            `json:"method"`
    URL     string            `json:"url"`
    Headers map[string]string `json:"headers"`
    Body    interface{}       `json:"body"`
    Timeout time.Duration     `json:"timeout"`
}
```

### LLM Agent Node
**Purpose**: Process data using Large Language Models

**Configuration Options**:
- **Provider**: OpenAI, Anthropic, Cohere, Local (Ollama)
- **Model**: GPT-4, Claude-3, Llama-2, etc.
- **Prompt Template**: Customizable prompt with variable substitution
- **Temperature**: Creativity/randomness control (0.0-1.0)
- **Max Tokens**: Response length limit
- **System Message**: Context and behavior instructions
- **Response Format**: JSON, text, structured output

**Input**: Data to be processed by the LLM
**Output**: LLM response and metadata

**Go Implementation**:
```go
type LLMAgentActivity struct {
    Provider     string                 `json:"provider"`
    Model        string                 `json:"model"`
    Prompt       string                 `json:"prompt"`
    Temperature  float64                `json:"temperature"`
    MaxTokens    int                    `json:"max_tokens"`
    SystemMsg    string                 `json:"system_message"`
    Variables    map[string]interface{} `json:"variables"`
}
```

## Project Structure
```
workflow-builder/
├── frontend/           # ReactFlow UI (React/TypeScript)
├── backend/           # Go backend with Temporal
│   ├── cmd/           # Application entry points
│   ├── internal/      # Private application code
│   │   ├── activities/    # Temporal activities
│   │   ├── workflows/     # Temporal workflows
│   │   ├── handlers/      # HTTP handlers
│   │   ├── models/        # Data models
│   │   └── services/      # Business logic
│   ├── pkg/           # Public packages
│   └── go.mod         # Go module definition
├── shared/            # Shared types and utilities
├── docker/            # Docker configurations
├── docs/              # Documentation
└── examples/          # Example workflows
```

## Go Backend Dependencies

### Core Dependencies
```go
// go.mod
module workflow-builder

go 1.21

require (
    go.temporal.io/sdk v1.25.0           // Temporal Go SDK
    github.com/gin-gonic/gin v1.9.1      // HTTP web framework
    gorm.io/gorm v1.25.5                 // ORM
    gorm.io/driver/postgres v1.5.4       // PostgreSQL driver
    github.com/go-redis/redis/v8 v8.11.5 // Redis client
    github.com/sashabaranov/go-openai v1.17.9 // OpenAI client
    github.com/anthropics/anthropic-sdk-go v0.1.0 // Anthropic client
    github.com/google/uuid v1.4.0        // UUID generation
    github.com/joho/godotenv v1.4.0      // Environment variables
    go.uber.org/zap v1.26.0              // Structured logging
)
```

### Key Go Packages for Activities
- **HTTP Client**: `net/http`, `github.com/go-resty/resty/v2`
- **LLM Integration**: `github.com/sashabaranov/go-openai`, `github.com/anthropics/anthropic-sdk-go`
- **Data Processing**: `encoding/json`, `github.com/tidwall/gjson`
- **File Operations**: `os`, `io/ioutil`, `path/filepath`
- **Database**: `gorm.io/gorm`, `database/sql`
- **Validation**: `github.com/go-playground/validator/v10`

## Contributing

1. Fork the repository
2. Create a feature branch
3. Implement changes with tests
4. Submit a pull request

## License

MIT License - see LICENSE file for details
