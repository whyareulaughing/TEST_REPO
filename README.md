# Xiaomi Miloco (Go Rewrite)

## 1. Project Overview
**Miloco** is a high-performance, local-first smart home backend system designed to bridge Xiaomi IoT devices (MIoT) with local AI Large Language Models (LLMs). This project is a complete rewrite of the original Python-based `xiaomi-miloco` into **Golang**, aiming for higher concurrency, lower latency, and easier deployment.

The system consists of two main services:
1.  **Miloco Server (`miloco-server`)**: The central brain handling device communication, automation rules, chat management, and API serving.
2.  **Miloco AI Engine (`miloco-ai-engine`)**: A dedicated inference service wrapping the C++ `llama-mico` library to provide LLM capabilities.

---

## 2. Architecture Blueprint

### 2.1 System Context
```mermaid
graph TD
    User[Web UI / User] -->|HTTP/REST| Server[Miloco Server (Go)]
    Server <-->|CGO/HTTP| AI[AI Engine (Go/C++)]
    Server <-->|HTTP/Signed| Cloud[Xiaomi Cloud API]
    Server -->|Local Network| Device[Local MIoT Devices]
    Server -->|SQL| DB[(SQLite)]
```

### 2.2 Directory Structure
The project follows the standard [Golang Project Layout](https://github.com/golang-standards/project-layout):

```
go-miloco/
├── cmd/                        # Application Entry Points
│   ├── miloco-server/          # Backend Server Main
│   └── miloco-ai-engine/       # AI Engine Main
├── internal/                   # Private Application Code
│   ├── miot/                   # Xiaomi Cloud/Device Client (Auth, APIs)
│   ├── server/                 # Server Components
│   │   ├── controller/         # Gin Handlers (HTTP Layer)
│   │   ├── service/            # Business Logic (Rules, Chat, Device Mgmt)
│   │   ├── dao/                # Data Access Objects (DB Layer)
│   │   ├── proxy/              # Device State Caching & Aggregation
│   │   └── automation/         # Rule Engine (Triggers & Actions)
│   └── ai_engine/              # AI Engine Components
│       └── core/               # CGO Wrappers for llama-mico
├── pkg/                        # Public Library Code
│   ├── database/               # Database Initialization & Schema
│   └── utils/                  # Shared Utilities
└── tests/                      # Integration & E2E Tests
```

---

## 3. Core Modules & Responsibilities

### 3.1 MIoT Client (`internal/miot`)
*   **Responsibility**: Handle all communication with Xiaomi's ecosystem.
*   **Key Features**:
    *   **Authentication**: OAuth2 flow with `account.xiaomi.com`.
    *   **Security**: Request signing using `HMAC-SHA256` + `SSecurity` (Session Security).
    *   **Device Management**: Fetch device lists (`/home/device_list`), camera details, and scenes.
    *   **Control**: Send RPC commands (`set_property`, `action`) to devices via Cloud API or Local Network (future).

### 3.2 Server Logic (`internal/server`)
*   **Proxy (`proxy`)**: Maintains an in-memory consistency layer of device states, periodically refreshed from the cloud.
*   **Automation (`automation`)**: A polling-based or event-driven engine that evaluates user-defined rules (e.g., "If Camera detects person, turn on Light").
*   **Chat**: Manages conversation history and context, forwarding prompts to the AI Engine.

### 3.3 AI Integration (`internal/ai_engine`)
*   **Wrapper**: Uses `CGO` to link against `libllama-mico.so`.
*   **Build Tags**: Supports `mock` build tag for development environments without the C++ library, and `cgo_real` for production inference.

### 3.4 Database (`pkg/database`)
*   **Technology**: SQLite3 (via `mattn/go-sqlite3`).
*   **Schema**:
    *   `kv`: Generic Key-Value store for tokens and configs.
    *   `trigger_rule`: Automation rules storage.
    *   `chat_history`: Conversation logs.
    *   `mcp_config`: Configuration for Model Context Protocol tools.

---

## 4. Development Guidelines

### 4.1 Principles
1.  **Local First**: Prefer local network communication with devices where possible (future scope).
2.  **Robust Auth**: Token management must be secure and persistent. Auto-refresh tokens before expiry.
3.  **Concurrency**: Use Go routines for non-blocking operations (e.g., device refreshing, rule evaluation).
4.  **Interface Driven**: Use interfaces (e.g., `MiotClient`) to allow easy mocking and testing.

### 4.2 Building
*   **Dev Mode (No C++ Lib)**:
    ```bash
    go build -tags mock ./cmd/miloco-ai-engine
    go build ./cmd/miloco-server
    ```
*   **Production Mode**:
    ```bash
    go build -tags cgo_real ./cmd/miloco-ai-engine
    ```

### 4.3 Testing
*   Unit tests should cover logic in `internal`.
*   Integration tests in `tests/` should use a temporary SQLite DB.

---

## 5. Future Roadmap
*   **MCP Integration**: Implement Model Context Protocol to allow the AI to actively call server tools.
*   **Vision**: Process RTSP streams from Xiaomi cameras using `FFmpeg` binding.
*   **HA Bridge**: Expose virtual devices to Home Assistant.
