# USD-BRL Exchange Rate System

A microservices-based system built in Go for real-time USD to BRL exchange rate monitoring, featuring HTTP API integration, SQLite persistence, and context-driven timeout management.

## 🏗️ Architecture

The system consists of two independent Go applications:

- **Server**: HTTP REST API server with external API integration and database persistence
- **Client**: HTTP client application with file-based data persistence

## 🎯 Features

### HTTP Server (`server.go`)
- **External API Integration**: Consumes `https://economia.awesomeapi.com.br/json/last/USD-BRL`
- **SQLite Persistence**: Stores exchange rate history with optimized 10ms write timeout
- **Context-based Timeouts**: 200ms timeout for external API calls
- **Structured Logging**: JSON-formatted logs using Go's slog package
- **RESTful Endpoint**: `GET /cotacao` on port 8080
- **Error Handling**: Graceful degradation with comprehensive error logging

### HTTP Client (`client.go`)
- **REST API Consumer**: Connects to local server with 300ms timeout
- **File Persistence**: Saves current rate to `cotacao.txt` in custom format
- **Context Management**: Timeout handling with structured error logging
- **Graceful Error Handling**: Comprehensive logging for debugging

## 🚀 Quick Start

### Prerequisites
- Go 1.23 or higher

### Installation & Execution

```bash
# Clone repository
git clone https://github.com/henriqueMontalione/cotacao-challenge.git
cd cotacao-challenge

# Install dependencies
go mod tidy

# Terminal 1 - Start server
go run server.go

# Terminal 2 - Run client
go run client.go
```

### Verify Results

```bash
# Check saved exchange rate
cat cotacao.txt
# Output: Dólar: 5.4274

# View database history (optional)
sqlite3 database.db "SELECT * FROM cotacoes ORDER BY created_at DESC LIMIT 5;"
```

## ⚙️ Configuration

### Timeout Settings
- **External API calls**: 200ms
- **Database operations**: 10ms
- **Client HTTP requests**: 300ms

### Database Schema
```sql
CREATE TABLE cotacoes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    pair TEXT NOT NULL,
    bid TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

## 🛠️ Technology Stack

- **Language**: Go 1.23
- **Database**: SQLite with pure Go driver (`modernc.org/sqlite`)
- **HTTP**: Go standard library (`net/http`)
- **Logging**: Structured logging with `log/slog`
- **Context**: Timeout and cancellation management
- **Architecture**: Clean Architecture principles with dependency injection

## 📊 API Endpoints

### GET /cotacao
Returns current USD-BRL exchange rate.

**Response:**
```json
{
  "bid": "5.4274"
}
```

**Status Codes:**
- `200`: Success
- `500`: External API timeout or database error

## 🏗️ Development

### Project Structure
```
├── server.go          # HTTP server implementation
├── client.go          # HTTP client implementation  
├── go.mod            # Go module configuration
└── README.md         # Project documentation
```

### Design Patterns
- **Constructor Pattern**: Dependency injection for testing
- **Error Wrapping**: Comprehensive error chain with context
- **Context Propagation**: Timeout management across service boundaries
- **Structured Logging**: JSON logs for production monitoring

## 🧪 Testing

```bash
# Test server endpoint
curl http://localhost:8080/cotacao

# Load testing (multiple requests)
for i in {1..10}; do curl http://localhost:8080/cotacao; done
```

## 📈 Production Considerations

Current timeout values are demonstration-optimized. For production environments, consider:
- **API timeouts**: 1-5 seconds
- **Database timeouts**: 100-500ms
- **Connection pooling**: Configure MaxIdleConns and IdleConnTimeout
- **Monitoring**: Implement health checks and metrics collection
- **Security**: Add authentication and rate limiting