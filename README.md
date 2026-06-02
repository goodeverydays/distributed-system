# Distributed

一个用 Go 语言从零构建的分布式系统框架，实现了服务注册与发现、集中式日志收集、HTTP 微服务通信等核心能力。

## 架构

```
┌─────────────────────────────────────────────────────┐
│                    Registry (:3000)                  │
│              服务注册 · 发现 · 变更推送               │
└──────┬──────────────────────────────────┬───────────┘
       │                          推送补丁 (patch)
       ▼                                  ▼
┌──────────────┐                  ┌──────────────┐
│  Log Service │◄──────依赖───────│Grading Service│
│   (:9527)    │    (日志转发)     │   (:9528)     │
│              │                  │               │
│ 集中式日志   │                  │ 学生成绩 API  │
└──────────────┘                  └───────────────┘
```

## 模块

| 模块 | 端口 | 说明 |
|------|------|------|
| **Registry** | `:3000` | 服务注册中心。接收注册请求，维护服务列表；当依赖项变更时，通过 Push 模式向相关服务推送增量补丁。 |
| **Log Service** | `:9527` | 集中式日志服务。提供 `/log` 端点接收日志消息，写入本地文件；通过自定义 `io.Writer` 将标准库日志自动转发至远程。 |
| **Grading Service** | `:9528` | 学生成绩管理 REST API。提供学生查询和成绩录入功能，依赖 Log Service 进行日志记录。 |
| **Service** | — | 共享的服务生命周期封装。统一处理 HTTP 路由注册、Registry 注册、优雅关闭等启动流程。 |

## 快速开始

### 前置条件

- Go 1.26+

### 启动（按顺序依次执行）

```bash
# 终端 1 — 注册中心（必须最先启动）
go run ./cmd/registryservice

# 终端 2 — 日志服务
go run ./cmd/logservice

# 终端 3 — 成绩服务
go run ./cmd/gradingservice
```

每个服务启动后，按任意键即可优雅关闭。

### API

```bash
# 获取所有学生
curl http://localhost:9528/students

# 获取单个学生
curl http://localhost:9528/students/1

# 添加成绩
curl -X POST http://localhost:9528/students/1 \
  -H "Content-Type: application/json" \
  -d '{"Title":"Quiz 2","Type":"Quiz","Score":93.0}'
```

## 设计要点

- **服务发现**：启动时自动注册，通过 `GetProvider` 按服务名获取可用节点
- **变更推送**：Registry 在服务增删时主动推送增量补丁（Added/Removed），避免全量拉取
- **并发安全**：全局状态使用 `sync.RWMutex` 保护，读多写少场景下减少锁竞争
- **优雅关闭**：基于 `context.Context` 实现，所有服务支持信号驱动的安全退出
- **零依赖**：仅使用 Go 标准库，无任何第三方依赖

## 项目结构

```
.
├── cmd/
│   ├── registryservice/main.go   # 注册中心入口
│   ├── logservice/main.go        # 日志服务入口
│   └── gradingservice/main.go    # 成绩服务入口
├── registry/
│   ├── registration.go           # 数据模型与常量
│   ├── server.go                 # Registry HTTP 服务端
│   └── client.go                 # 服务注册客户端 & 本地发现
├── log/
│   ├── server.go                 # 日志收集服务端
│   └── client.go                 # 远程日志写入器
├── grades/
│   ├── grades.go                 # Student/Grade 类型定义
│   ├── server.go                 # HTTP 路由与处理
│   └── mockdata.go               # 示例数据
├── service/
│   └── service.go                # 通用服务生命周期
├── go.mod
└── README.md
```

## 后续规划

- [ ] 健康检查与自动摘除不健康节点
- [ ] 加权负载均衡替代随机选路
- [ ] 熔断器与重试机制
- [ ] 数据持久化
- [ ] 指标采集与链路追踪
