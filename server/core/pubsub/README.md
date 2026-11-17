# core/pubsub

mitt 风格的事件发布/订阅（`Emitter`），提供**统一 API + 可插拔的多种后端**。

- **统一 API**：无论单机还是集群，调用方只面对同一套接口 —— `On` / `Off` / `Emit`，
  按事件类型分发，支持通配符 `*`（语义参考 [mitt.js](https://github.com/developit/mitt)）。
- **可插拔后端**：底层传输可插拔，当前内置 `local`（进程内分发）与 `redis`（Redis Pub/Sub 跨实例广播）；
  NATS / Kafka 等只需实现 `Emitter` 接口即可接入。
- **纯传输**：本包不含任何业务语义，载荷统一为 `[]byte`，编码/解码由调用方负责。

> 为让各后端语义一致（跨进程必须可序列化），`Emit`/`Handler` 统一使用
> `[]byte` 作为载荷。上层（如 `core/ws`）自行定义业务消息结构，发送时序列化、接收时反序列化。

---

## 核心概念

### Handler — 事件处理函数

```go
type Handler func(payload []byte) // payload 为透明字节载荷，订阅方自行解码
```

### Emitter — mitt 风格事件总线接口

```go
type Emitter interface {
    // 订阅某类型事件（All "*" 监听全部），返回取消订阅函数
    On(eventType string, h Handler) (cancel func())
    // 移除该类型下的全部订阅
    Off(eventType string)
    // 发布事件（redis 经总线广播到所有实例，含本实例）
    Emit(eventType string, payload []byte) error
    // 关闭并释放资源，幂等
    Close() error
}
```

`All = "*"`：订阅它可收到任意类型事件。

---

## 后端

| 后端 | 适用场景 | 行为 |
|---|---|---|
| `local` | 单实例 / 测试 | 基于内存 `registry` 直接同步分发，事件只在当前进程内广播，无网络传输；`Emit` 恒定返回 `nil` |
| `redis` | 单实例 / 多实例集群 | 事件类型映射到 Redis 频道 `{prefix}{eventType}`；`Emit` 发布到 Redis，各实例（含自身）经 `PSubscribe("{prefix}*")` 订阅循环收到后本地分发，实现跨实例广播 |

各后端共用内部 `registry`（`registry.go`）负责 handler 存储与按类型 + 通配符分发。

---

## 配置与创建

当前内置两种后端，各对应一个构造工厂，按需选择：

```go
import "github.com/redis/go-redis/v9"

// local：本地（进程内）Emitter，无外部依赖，事件只在当前进程分发。
// 常用于单实例部署或单元测试。
func NewLocalPubSub() (Emitter, error)

// redis：Redis 后端 Emitter，并启动后台订阅循环。
//   - redisClient：Redis 连接（必填，传 nil 会在运行时订阅阶段报错）
//   - prefix：     事件频道前缀，建议带业务/项目前缀以隔离不同业务
func NewRedisPubSub(redisClient *redis.Client, prefix string) (Emitter, error)
```

Redis 的 `prefix` 会自动叠加 `config.RedisConfig.RedisPrefix`，再拼接到事件类型前构成频道
（`{RedisPrefix}{prefix}{eventType}`），并通过 `PSubscribe("{RedisPrefix}{prefix}*")`
一次性订阅该前缀下的所有事件类型。
**两个构造函数均始终返回 `nil` 错误**（保留 error 返回值以便后续接入其它后端或校验）。

---

## 使用示例

### 1. 通用用法

```go
// 单实例/测试：本地进程内分发，无需 Redis
em, err := pubsub.NewLocalPubSub()
if err != nil {
    log.Fatal(err)
}
defer em.Close()

// 多实例集群：经 Redis 跨实例广播
// em, err := pubsub.NewRedisPubSub(redisClient, "myapp:ev:")

// 订阅某类型，On 返回取消订阅函数
unsub := em.On("user.login", func(payload []byte) {
    var uid string
    json.Unmarshal(payload, &uid)
    // ...
})
defer unsub()

// 通配：监听所有事件
em.On(pubsub.All, func(payload []byte) { /* 任意事件 */ })

// 发布事件（payload 自行序列化）
data, _ := json.Marshal("uid-123")
em.Emit("user.login", data)

// 移除某类型全部订阅
em.Off("user.login")
```

> 调用方只依赖 `Emitter` 接口；切换 `local` / `redis` 或新增后端时，
> 只需替换构造工厂，业务分发逻辑无需任何改动。

### 2. 业务层在其上构建（以 `core/ws` 为例）

`ws` 以业务消息类型为事件名，自行完成序列化/反序列化：

```go
// 订阅：按消息类型注册 handler
em.On(string(MsgTypeUser), func(payload []byte) {
    var msg WsMessage
    json.Unmarshal(payload, &msg)
    localSendToUser(msg.Target, []byte(msg.Data))
})

// 发布：业务消息 -> []byte -> Emit
payload, _ := json.Marshal(WsMessage{Type: MsgTypeUser, Target: uid, Data: data, NodeID: nodeID})
em.Emit(string(MsgTypeUser), payload)
```

---

## 扩展新后端（NATS / Kafka 等）

1. 在包内新建文件（如 `nats.go`），实现 `Emitter` 接口：
   - `On` / `Off`：复用内部 `registry`（`newRegistry()`）。
   - `Emit`：把 payload 发到对应主题。
   - 后台订阅循环：收到消息后还原 `eventType` 并调用 `registry.dispatch(eventType, payload)`。
   - `Close`：释放连接并 `reset` 注册表，并用 `sync.Once` 保证幂等。
2. 新增对应的构造工厂（如 `NewNatsPubSub(...)`），供调用方按需选择。

调用方只需在创建时替换工厂，业务分发逻辑无需任何改动。

---

## 设计原则

- **统一 API**：同一套 mitt 风格接口，切换后端零业务改动。
- **纯传输**：不定义消息类型、路由、节点标识等业务字段，只传输 `[]byte`。
- **易扩展**：新增后端只需实现接口并复用 `registry`，再暴露一个构造工厂。
- **线程安全**：`registry` 以 `RWMutex` 保护，分发前快照，避免 handler 内再订阅/取消导致的死锁。
- **幂等关闭**：`Close` 使用 `sync.Once` 包裹，可安全多次调用；关闭后 `Emit` 直接返回 `nil`。
