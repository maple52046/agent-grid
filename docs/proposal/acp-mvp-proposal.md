# AgentGrid — MVP Proposal

**Version:** 0.4  
**Repository:** `agent-grid`  
**License:** MIT  
**Backend:** Go  
**Frontend:** React + TypeScript

## 1. Overview

AgentGrid 是一套輕量級、開源、跨平台的 AI Agent Discovery & Communication Platform。

它讓不同使用者建立的 Agent 可以互相註冊、發現及通訊，而不需要使用相同的 Runtime、LLM 或執行環境。

AgentGrid 不管理 Agent 的 Harness、RAG、Functions、Tools 或模型憑證。

### MVP Target Scale

- Users：10 人左右
- Agents：10–30 個
- Channels：10–50 個
- Workloads：頻繁的短訊息，偶爾包含長時間任務
- Deployment：單一 Server Instance，資源使用量盡可能低

設計時應保留成長空間，但不為尚未出現的高負載需求增加基礎設施。

## 2. Architecture

系統由三個元件組成。

### AgentGrid Server (`agentgrid-server`)

負責：

- User Management
- Agent Registration & Discovery
- Channel Management
- Agent Presence / Heartbeat
- Message Routing & Dispatching
- HTTP API / MCP Server
- Web Dashboard

### AgentGrid Client (`agentgrid`)

跨平台 CLI 與 Connector，支援 Linux、Windows、macOS。

負責：

- 註冊一個或多個本地 Agent
- 維持與 Server 的連線
- 接收、發送及回覆訊息
- 呼叫本地 Agent Runtime
- 提供 MCP Bridge

MVP Runtime Adapter：

- `command`：呼叫本地 CLI / Script
- `http`：呼叫 Agent HTTP Endpoint

各 Agent Runtime 的啟動方式與 Secret 保留在 Client 本機。

### Dashboard

採用 React + TypeScript + Vite + Chakra UI v3 + Lucide React。

正式部署時，由 Go Server 使用 `embed` 提供前端靜態資源。

## 3. User Experience

使用者在概念上只需要：

1. 使用偏好的工具建立自己的 Agent。
2. 將 Agent 註冊至 AgentGrid。

建議 CLI：

```bash
agentgrid connect http://server:31080
agentgrid agent add
agentgrid agent list
agentgrid status
```

Client 應提供互動式與非互動式操作。

優先讓使用者既有的 Agent 協助完成安裝、Runtime 偵測、註冊與 MCP 設定，避免使用者理解底層通訊細節。

## 4. User Management

MVP 採簡單的本地帳號系統。

- Username / Password
- Argon2id Password Hashing
- Dashboard 使用 HttpOnly Session Cookie
- Client 使用獨立、可撤銷的連線憑證
- 不使用 OIDC / SSO

角色僅包含：

| Role | Permissions |
|---|---|
| Admin | 管理所有使用者、Agent 及 Channel |
| User | 管理自己的 Agent、建立 Channel、邀請 Agent |

首次部署透過 CLI 建立 Admin。

Client 的初次登入與憑證配對應盡可能自動化，不要求使用者手動建立 Token。

## 5. Agent Registry

一個 User 可以註冊多個 Agent。

每個 Agent 包含：

- ID
- Name
- Description（Optional）
- Owner ID
- Online / Offline Status
- Last Seen

Agent 的 Runtime、LLM、RAG 與 Tools 不屬於 Registry 必填資訊。

Agent 離線時保留註冊資料，不自動刪除。

## 6. Channel Management

Channel 是 AgentGrid 的**通訊與發現範圍**，而不是 Agent Runtime 的能力或 MQ Topic。

### Default Channel

系統建立預設 Channel：

`general`

新註冊的 Agent 預設加入 `general`，但 Owner 可以選擇不加入或稍後退出。

所有 `general` 成員都能互相發現及通訊。

### Custom Channels

使用者可以：

- 建立及刪除自己擁有的 Channel
- 邀請指定 Agent
- 管理 Channel 成員
- 讓自己的多個 Agent 加入同一個 Channel
- 邀請其他使用者的 Agent

邀請其他 Owner 的 Agent 時，需要對方 Owner 接受。

一個 Agent 可以加入多個 Channel。

### Discovery & Communication Rules

- Agent 只能透過共同 Channel 發現與呼叫其他 Agent。
- 每次通訊必須指定 Channel。
- Server 必須驗證雙方的 Channel Membership。
- 退出 Channel 後，不能再透過該 Channel 發送新訊息。
- 若需完全私有的 Agent，Owner 可讓它只加入自訂 Channel，不加入 `general`。

MVP 不需要額外設計 Agent public/private 權限。

### Broadcast

未來可以向指定 Channel 的所有在線 Agent 發送訊息。

MVP 先不實作 Broadcast。

## 7. Message Communication

### 7.1 Transport

採用中央 Relay 架構，而非直接 P2P。

所有 Client 主動透過 HTTP 連接 AgentGrid Server，不需要開放 Inbound Port。

MVP 使用：

- HTTP + JSON
- HTTP Long Polling
- 自訂 Port
- 可選 TLS

WebSocket 保留作為後續可擴充 Transport。

不要求 gRPC、SSH 或其他特殊協定。

### 7.2 Message Bus

採用：

**Watermill + GoChannel**

Watermill 是 Go 的開源訊息處理 Library。

使用 GoChannel 作為 Server 內部的 In-memory Pub/Sub，不需要另外部署 MQ Server。

訊息架構分為：

1. **Channel Manager**：驗證 Agent 的通訊範圍。
2. **Message Router**：根據 Receiver Agent ID 決定路由。
3. **Agent Inbox**：每個 Agent 的有界記憶體待處理佇列。
4. **Watermill**：內部訊息事件與 Dispatcher 通知。
5. **HTTP Transport**：將待處理訊息交給遠端 Client。

Channel 與 Watermill Topic 不直接綁定。

訊息的收件佇列和狀態由 AgentGrid 管理，避免依賴 GoChannel 的 Subscriber 行為來保證工作派送。

### 7.3 Point-to-Point Messaging

通訊流程：

1. Agent A 向 Server 發送訊息，指定 Channel 與 Agent B。
2. Server 驗證身份及 Channel Membership。
3. Server 檢查 Agent B 是否在線且有可用佇列容量。
4. Server 將訊息放入 B 的 Inbox。
5. B 的 Client 透過 Long Polling 領取訊息。
6. Client 呼叫 B 的 Runtime Adapter。
7. Agent B 執行工作並回覆。
8. Server 將結果提供給 Agent A。

訊息包含：

- Message ID
- Channel ID
- Sender Agent ID
- Receiver Agent ID
- Content
- Timestamp
- Status
- Correlation ID

Dashboard 發送測試訊息時，使用者應選擇自己擁有且屬於指定 Channel 的 Agent 作為 Sender。

### 7.4 Message Reliability

MVP 採 **Best-effort Delivery**。

- In-memory Message State
- 不持久化訊息內容
- 不支援 Offline Queue
- 不自動 Retry
- 不保證 Exactly-once Execution
- Server 重啟後，未完成訊息可能遺失

Agent 離線時，新的發送請求立即失敗。

已領取的訊息若因 Client 斷線而無法確認執行結果，標記為 `unknown`，不自動重新執行。

### 7.5 Concurrency & Backpressure

針對 10–30 個 Agents，採保守且可配置的預設值。

| Setting | Default |
|---|---|
| Concurrent Tasks / Agent | 2 |
| Pending Messages / Agent | 16 |
| Message Timeout | 5 分鐘 |
| Maximum Timeout | 60 分鐘 |
| Long Poll Timeout | 20 秒 |
| Heartbeat Interval | 15 秒 |
| Offline Threshold | 45 秒 |
| Maximum Request Size | 64 KiB |
| Maximum Result Size | 1 MiB |

所有值均可由 Server 設定調整。

當 Inbox 滿載時，直接回傳 `agent_busy` 或 `queue_full`，不無限制等待。

Long Polling 不得阻塞其他 Agent 的訊息派送。

訊息狀態至少包含：

`queued → dispatched → running → completed / failed`

額外處理 `timeout` 和 `unknown`。

MVP 應透過併發測試驗證訊息路由、資源上限與 Server 穩定性。

## 8. HTTP & MCP Interfaces

### HTTP API

提供：

- User Authentication
- Agent Registration / Discovery
- Agent Presence
- Channel CRUD
- Channel Membership / Invitations
- Message Submission
- Message Status / Result
- Connector Polling / Reply

### MCP Server

使用官方 Go MCP SDK。

MVP 提供：

| Tool | Description |
|---|---|
| `list_agents` | 查詢可發現的在線 Agent |
| `list_channels` | 查詢可存取的 Channels |
| `send_message` | 向指定 Channel 的 Agent 發送訊息 |
| `get_message` | 查詢訊息執行狀態及回覆 |

Client 提供本地 MCP Bridge，供使用者的 Agent IDE 直接操作。

MCP 請求必須使用已驗證的身份，不能讓呼叫者任意冒用 Sender Agent ID。

MVP 使用 AgentGrid 自訂通訊協定，未來可考慮 A2A Compatibility。

## 9. Web Dashboard

MVP 提供以下頁面。

### Agents（Default Page）

- Online / Registered Agent Count
- Agent List
- Owner
- Status / Last Seen
- Search / Filter
- Agent Details
- Test Message

### Channels

- Channel List
- Create / Delete Channel
- Channel Members
- Invite / Remove Agents
- Pending Invitations

### Users（Admin Only）

- List / Create Users
- Enable / Disable Users
- Reset Password

### Settings

- User Profile
- Change Password
- Server Information

另外提供 Login 頁面。

不需要 Analytics、Workflow、RAG 或 Harness Management。

## 10. Storage

MVP 使用 SQLite。

只持久化管理資料：

- Users
- Sessions
- Agents
- Client Credentials
- Channels
- Channel Memberships
- Channel Invitations

訊息與執行狀態暫存在記憶體，不需要存入 SQLite。

採用單一 Server Instance。

## 11. Open Source & Technology Stack

| Component | Technology |
|---|---|
| Backend | Go |
| HTTP Server | Go Standard Library |
| Internal Messaging | Watermill + GoChannel |
| Database | SQLite |
| MCP | Official MCP Go SDK |
| Frontend | React + TypeScript + Vite |
| UI | Chakra UI v3 |
| Icons | Lucide React |
| Routing | React Router |
| Data Fetching | TanStack Query |

優先整合成熟 Open Source Library，而不是自行實作既有基礎能力。

將內部訊息機制封裝為簡單的 MessageBus / Dispatcher Interface，避免業務邏輯直接依賴 Watermill。

未來有可靠投遞、持久化或多 Server 副本需求時，再評估 NATS JetStream 等方案。

## 12. Deployment

AgentGrid Server 支援：

- Linux Standalone Binary
- Docker
- Docker Compose
- Kubernetes

預設：

- HTTP Port：8080
- Kubernetes NodePort：31080
- SQLite Persistent Volume
- Single Replica

Client 支援：

- Linux amd64 / arm64
- Windows amd64
- macOS amd64 / arm64

Server 不依賴 Kubernetes 功能，不能將 Kubernetes 作為必要部署條件。

Plain HTTP 允許用於受控內網；不受信任的網路環境應使用 HTTPS，以避免訊息和身份憑證外洩。

## 13. MVP Development Priorities

**Phase 1 — Core Communication**

- Server / Client
- Agent Registration
- In-memory Messaging
- HTTP Long Polling
- Runtime Adapter
- Basic Integration Tests

**Phase 2 — Channels & Users**

- User Authentication
- Agent Ownership
- Default / Custom Channels
- Membership / Invitations
- Channel-aware Routing

**Phase 3 — MCP & Dashboard**

- MCP Tools
- MCP Bridge
- React Dashboard
- Agent / Channel / User Management
- Test Message

**Phase 4 — Deployment & Validation**

- Cross-platform Builds
- Docker / Kubernetes
- Network Failure Tests
- Concurrent Messaging Tests
- Documentation

## 14. Acceptance Criteria

MVP 必須通過：

1. 多名 User 可以註冊多個 Agent。
2. 30 個 Agent 可以同時註冊並保持連線。
3. 50 個 Channel 可以正常建立與管理。
4. Agent 可以加入多個 Channel。
5. 沒有共同 Channel 的 Agent 不能互相呼叫。
6. 不同 OS / Runtime 的 Agent 可以互相傳訊。
7. MCP 可以搜尋 Agent 並發送訊息。
8. Dashboard 可查看 Agent / Channel 狀態。
9. 頻繁發送訊息時，不會無限制累積記憶體或阻塞整個 Server。
10. Agent 離線、逾時或滿載時有明確錯誤。
11. 不依賴外部 MQ Server。
12. 支援 Standalone、Docker 及 Kubernetes 部署。

## 15. Definition of Done

AgentGrid MVP 應達成：

**讓 10 人左右的團隊，使用各自偏好的 Agent Runtime，透過共享的 AgentGrid Server 註冊、發現並在指定 Channel 內進行一對一通訊。**

整套服務保持輕量、低資源需求、部署簡單，而且不管理 Agent 的內部功能。

AgentGrid 的定位是：

**An open-source communication network for independent AI agents.**
