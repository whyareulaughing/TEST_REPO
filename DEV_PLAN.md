# Development Plan

This document outlines the roadmap for the Go rewrite of Xiaomi Miloco. It is divided into versioned milestones, with specific tasks and **AI Prompts** to guide implementation.

---

## Version 1.0: MVP (Minimum Viable Product)
**Goal**: Establish a functional system that can authenticate, manage devices, and perform basic chat interactions.

### TASK001: Device Control Implementation
*   **Version**: 1.0
*   **Status**: **Planned**
*   **Description**: The current `miot` client is read-only. We need to implement write capabilities to control devices.
*   **Subtasks**:
    1.  Add `SetProperty` method to `MiotClient` interface and `Client` struct.
    2.  Add `CallAction` method to `MiotClient` interface and `Client` struct.
    3.  Implement the JSON-RPC payload formatting required by Xiaomi Cloud (`/miotspec/prop/set`, `/miotspec/action`).
    4.  Expose these capabilities via `miloco-server` API (`POST /api/device/control`).

#### AI Prompt for TASK001
> You are an expert Go developer. Your task is to implement device control logic in the `internal/miot` package.
> 1.  In `internal/miot/client.go`:
>     - Implement a method `SetProperty(did string, siid int, piid int, value interface{}) error`. It should send a POST request to `/miotspec/prop/set` with payload `{"params": [{"did": did, "siid": siid, "piid": piid, "value": value}]}`. Ensure the request is signed and authenticated.
>     - Implement a method `CallAction(did string, siid int, aiid int, in []interface{}) error`. It should send a POST request to `/miotspec/action` with appropriate payload structure.
> 2.  Update the `MiotClient` interface in `internal/miot/types.go` to include these methods.
> 3.  In `cmd/miloco-server/main.go` (or a new controller file), add a POST endpoint `/api/device/set_property` that accepts JSON `{"did": "...", "siid": 1, "piid": 2, "value": "..."}` and calls the proxy/client.
> 4.  Write a unit test in `internal/miot/client_test.go` (create if needed) that verifies the payload construction (you can mock the HTTP transport).

---

### TASK002: Basic Automation Engine
*   **Version**: 1.0
*   **Status**: **Planned**
*   **Description**: Implement the core logic to evaluate "If This Then That" rules.
*   **Subtasks**:
    1.  Define `Rule`, `Condition`, and `Action` structs in `internal/server/automation/types.go` matching the database schema.
    2.  Create an `AutomationService` that loads enabled rules from the DB on startup.
    3.  Implement a `Evaluate(deviceState)` method that checks if a rule condition is met.
    4.  Implement an `Execute(action)` method that calls the `miot` client.
    5.  Run a background goroutine loop that periodically checks conditions (polling mode).

#### AI Prompt for TASK002
> You are an expert Go developer. Your task is to implement the Automation Rule Engine.
> 1.  Create a new package `internal/server/automation`.
> 2.  Define structs mapping to the `trigger_rule` table JSON fields. A Rule typically has a `Condition` (e.g., `prop_val == X`) and an `ExecuteInfo` (e.g., call action).
> 3.  Create `automation.go`:
>     - Implement `Engine` struct holding references to `MiotProxy` and `KVDao`.
>     - Implement `LoadRules()`: Fetch all enabled rules from SQLite `trigger_rule` table.
>     - Implement `Start()`: A blocking function (run in goroutine) that polls device states from `MiotProxy` every 5 seconds.
>     - Implement `evaluateRule(rule, state)`: Check if the device state satisfies the condition.
>     - Implement `executeRule(rule)`: Use `MiotProxy` to send commands to devices.
> 4.  Integrate this engine into `cmd/miloco-server/main.go`: Initialize it and start it in a goroutine.

---

### TASK003: Chat Context & History
*   **Version**: 1.0
*   **Status**: **Planned**
*   **Description**: Improve the chat experience by maintaining conversation history in the database.
*   **Subtasks**:
    1.  Create `ChatDAO` in `internal/server/dao` to CRUD `chat_history` table.
    2.  Update `AIService` to append new messages to history before sending to AI.
    3.  Retrieve recent history to send as context to the AI Engine (if supported by engine API).

#### AI Prompt for TASK003
> You are an expert Go developer. Your task is to add chat history persistence.
> 1.  In `internal/server/dao/chat_dao.go`, implement `SaveMessage(sessionID string, role string, content string)` and `GetHistory(sessionID string) ([]Message, error)`.
> 2.  Update the `ChatRequest` in `internal/server/service/ai_service.go` to include a `SessionID`.
> 3.  In the `ChatPrompt` method:
>     - First, save the User's message to DB.
>     - (Optional) Fetch recent context.
>     - Call the AI Engine.
>     - Save the AI's response to DB.
> 4.  Ensure the SQLite table `chat_history` is used correctly (JSON storage for messages may be needed).

---

## Version 2.0: Advanced Integration
**Goal**: Integrate Vision (Cameras) and MCP (Tool Use).

### TASK004: Camera Stream Handling
*   **Version**: 2.0
*   **Status**: **Planned**
*   **Description**: Support real-time video streaming processing.
*   **Subtasks**:
    1.  Research/Implement a Go wrapper for FFMpeg or use `gocv` (OpenCV).
    2.  Implement `StreamManager` to handle RTSP URLs obtained from `miot`.
    3.  Implement frame extraction logic (getting a snapshot every X seconds).

#### AI Prompt for TASK004
> Your task is to implement Camera Stream handling.
> 1.  Create `pkg/vision/ffmpeg.go`. Use `os/exec` to call `ffmpeg` CLI to grab a screenshot from an RTSP URL, or use a Go library like `github.com/u2takey/ffmpeg-go`.
> 2.  In `internal/server/service`, create `CameraService`.
> 3.  Implement `GetSnapshot(did string)`:
>     - Retrieve the camera's current stream URL via `miot` client (requires implementing `GetStreamURL` in miot).
>     - Use the vision package to capture a frame.
>     - Return the image bytes.
> 4.  Cache the stream URL as it has an expiry.

---

### TASK005: MCP Client
*   **Version**: 2.0
*   **Status**: **Planned**
*   **Description**: Implement Model Context Protocol client to allow AI to call tools.
*   **Subtasks**:
    1.  Define MCP Tool structures in `pkg/mcp`.
    2.  Implement `McpClient` that can connect to MCP servers (stdio or SSE).
    3.  Expose `miloco` tools (like `control_device`) via MCP to the AI.

#### AI Prompt for TASK005
> Your task is to implement the MCP (Model Context Protocol) integration.
> 1.  Create `internal/server/mcp`.
> 2.  Implement a `ToolRegistry` that holds available Go functions (e.g., `TurnOnLight`).
> 3.  Implement a method `GetToolsJSON()` that returns the OpenAI function calling schema for these tools.
> 4.  Update `AIService` to pass these tool definitions to the AI Engine during prompt requests.
> 5.  Implement a `HandleToolCall` loop: If AI returns a tool call, execute the corresponding Go function in `ToolRegistry` and feed the result back to AI.

---

## Version 3.0: Optimization
**Goal**: Performance tuning, Plugin system, and HA Bridge.

### TASK006: Home Assistant Bridge
*   **Version**: 3.0
*   **Status**: **Planned**
*   **Description**: Expose Miloco managed devices to Home Assistant via MQTT or API.
*   **Subtasks**:
    1.  Implement MQTT client.
    2.  Publish Auto-Discovery configs for HA.

#### AI Prompt for TASK006
> Your task is to bridge Miloco to Home Assistant.
> 1.  Add `internal/server/bridge/mqtt.go` using `paho.mqtt.golang`.
> 2.  Implement `PublishDiscovery(device DeviceInfo)`: Send a JSON config to `homeassistant/switch/<did>/config`.
> 3.  Listen to command topics `homeassistant/switch/<did>/set` and trigger `miot` control.
