# core/ordered_queue —— 分片有序队列

**按业务键分片、每片单消费者**的有序队列：同一 `shardKey`（如 `deviceId`）的消息严格按投递顺序被串行处理。

与 `core/queue` 的区别只有一个，但这个区别决定了它独立成包：

| | `core/queue` | `core/ordered_queue` |
|---|---|---|
| 消费方式 | 多 worker 竞争消费，吞吐优先 | 按 key 分片，每片全局仅一个消费者，顺序优先 |
| 顺序保证 | 取用顺序 FIFO，**完成顺序不保证** | 同分片键严格按投递顺序处理 |
| 并发参数 | `Consume` 传 `concurrency` | 构造时定 `shards`，运行期不可改 |
| 重复消费 | 点对点，单条只被一个 worker 取到 | 同分片单消费者，不会并发处理同一条 |

- 典型用途：IoT 设备报文。同一设备先后两条报文若并发处理，后到的可能先落库，在线/告警状态机出现「旧值覆盖新值」。按 `deviceId` 分片后同设备必同片，顺序由结构本身保证，业务侧无需加锁。
- 统一 `OrderedQueue` 接口，调用方不感知后端；当前内置 `redis`。
- 消息体为 `[]byte`，业务层自行序列化；队列不关心任务类型。
- 优雅退出：`Close()` 停止取新消息，等待在途消息处理完成；Redis 客户端由 `core` 统一管理，本包不关闭。

---

## 一、使用方式

### 1. 创建队列

通过 `NewRedisOrderedQueue` 创建。项目全局实例见 `core/queue.go` 的 `core.OrderedQueue`，业务层可直接复用。

```go
import (
    "x_admin/core"
    "x_admin/core/ordered_queue"
)

// 第三参数为分片数，0 表示使用 DefaultShards(16)
q, err := ordered_queue.NewRedisOrderedQueue(core.Redis, "oqueue:", 0)
```

- `prefix` 会自动叠加 `config.RedisConfig.RedisPrefix`（见 `config.go`），即实际键前缀为 `{RedisPrefix}oqueue:`。
- **分片数一经投产不要改**：改 `N` 会让同一设备的存量消息与新消息落到不同分片，顺序当场断裂。必须换队列名（或等旧分片排空）后再改；因此只做构造期参数，不支持运行时热调。

### 2. 投递消息

`Enqueue` 按 `shardKey` 哈希投递到对应分片尾部：

```go
// 同一 deviceId 的消息必落同一分片，且保持投递顺序
err := q.Enqueue("iot:ingest", deviceId, payload)
```

- `shardKey` 是决定顺序的业务键（如 `deviceId`），不是消息体本身。
- 同一 `shardKey` 的先后投递顺序，即该 key 的处理顺序。多生产者并发 `RPUSH` 本身有竞态，所以**不保证入队侧顺序**。

### 3. 消费消息

`Consume` 为每个分片起一个认领协程，抢到租约就串行消费，抢不到说明其他实例正持有：

```go
q.Consume(ctx, "iot:ingest", func(ctx context.Context, body []byte) error {
    var msg IotMessage
    if err := json.Unmarshal(body, &msg); err != nil {
        return err
    }
    return handleDeviceMessage(ctx, msg)
})
```

- **同一 `name` 只能在本实例启动一次消费**：重复 `Consume` 会直接返回错误（内部 `live[name]` 守卫），因为第二个消费者会当场破坏有序性。
- `ctx` 取消后停止取新消息，已在途消息仍处理完。
- `Handler` 返回 `error` 仅记录日志，**不重试**（有序队列就地重试会阻塞同片全部后续消息）。

---

## 二、技术细节

### 架构与接口

```go
type Handler func(ctx context.Context, body []byte) error

type OrderedQueue interface {
    Enqueue(name string, shardKey string, payload any) error
    Consume(ctx context.Context, name string, handler Handler) error
    Close() error
}
```

### Redis 键布局

| 键 | 类型 | 说明 |
|---|---|---|
| `{Prefix}{name}:{idx}` | List | 分片消息体（`RPUSH` 右进 / `BLPOP` 左出，合成 FIFO） |
| `{Prefix}{name}:lease:{idx}` | String | 分片租约，值为持有者 ID（`holder`），带 TTL |

### 分片算法

`shardOf` 使用 **FNV-1a(32) 取模**（`redis.go:106`）：

- 输入相同则结果恒定，同一 `shardKey` 永远落同一片。
- 刻意不用 Go 的 `maphash`：它每次进程启动换随机种子，重启后同一设备会落到别的分片，与仍在旧分片排队的消息当场断开顺序关系。

### 后端实现（redis）

文件：`redis.go`

- **投递**：`RPUSH {Prefix}{name}:{idx} body`（右进），配合 `BLPOP` 左出构成 FIFO；入队动作计入 `wg`（推前 `Add`，写成功后 `Done`）。
- **消费**：`Consume` 起 `shards` 个 `claimLoop`，每片一个。`claimLoop` 用 `SETNX key holder EX leaseTTL` 抢租约：
  - 抢到 → 进入 `consumeShard` 串行消费，取一条处理一条（处理期间不取下一条，否则乱序）；
  - 出错 → 按 `leaseRenew`(5s) 退避重试；
  - 抢不到（租约被别的实例持有）→ 按 `reclaimWait`(7.5s) 退避，实例间自动分摊；
  - `consumeShard` 退出后无论失锁还是停机都调用 `release` 主动交回租约，让别的实例不必等满 TTL 就能接管。
- **空轮与抖动**：`BLPOP` 超时有限（`blpopTimeout = 5s`，无消息返回 `redis.Nil` 直接续循环）；命令出错时 `sleep 100ms` 退避。超时不给限会让 `Close()` 只关 `stopCh` 时醒不过来，`wg.Wait` 挂到下一条消息才退。
- **续租**：`startRenewer` 独立协程按 `leaseRenew = leaseTTL/3 = 5s` 用 Lua 续租，不依赖消费循环推进 —— 否则一条卡过 `leaseTTL` 的慢消息会让租约到期被别家抢走，同片出现两个消费者而当场断序。续租失败或发现租约易主时关闭 `lost` 通道，消费循环让位重抢。
- **租约时间与兜底**：`leaseTTL = 15s`（持有者崩溃后其他实例最迟 15s 接管），`release` 用独立 2s 超时 ctx 且允许失败（TTL 兜底）。

### 归属校验脚本

续租与释放都先校验持有者，防止「本地以为还持有、实际已被别家抢走」时误伤别人的租约：

```lua
-- renewScript：GET == holder 才 PEXPIRE
-- releaseScript：GET == holder 才 DEL
```

均为单键脚本，只用 `GET` / `PEXPIRE` / `DEL` 基础命令，无额外 Lua 特性依赖。

> `holder` 为随机 16 字节 hex（见 `newHolderID`）。不复用 `util/redis_lock`，因为 `util` 依赖 `core`，而本包被 `core` 引用，会成循环依赖。

### 数据安全与优雅退出

- `ctx` 取消或 `Close()` **只停止「取新消息」**，已在途消息一定处理完；`Handler` 执行期间不受 `ctx` 打断。
- 取出消息即计入 `wg`，处理完 `wg.Done()`；`handler` panic 被逐条 `recover` 兜底且仍 `Done()`，不会卡死计数或拖垮消费者。
- 取出即出队：即使本协程已在失锁临界，也必须处理完这一条，否则消息凭空丢失。
- `Close()`：先 `close(stopCh)` 停取新消息，再 `wg.Wait()` 等待在途完成（消费者最多再空转一个 `blpopTimeout` 即退出，不会长挂）。`stopCh` 由 `closeOnce` 保证只关一次。
- 分片 List 里没取走的消息不丢（留在 Redis），租约释放后由其他实例接着消费。

### 并发与语义

- **同片严格有序**：「一片一消费者」与「取一条处理一条」两条缺一不可，少任何一条都会退化成乱序。
- **同片串行、跨片并行**：不同分片键由不同 `claimLoop` 并发处理；全局最大并行度 = 分片数。
- **at-most-once**：`BLPOP` 取出即出队，处理中进程崩溃会丢当前这一条（不防崩溃，仅防正常退出丢消息）。
- **不重试**：就地重试会阻塞同片全部后续消息，需要重试应配死信队列（DLQ）。
- **只保证同分片键有序**：不保证跨键顺序，也不保证入队侧顺序。

---

## 三、已知限制与后续扩展

- **失败重试 / 死信队列**：`Handler` 返回 error 仅记录日志即丢弃；可引入重试计数与 DLQ。
- **ACK 机制**：取出即出队，处理中崩溃会丢消息；可改用 `LMOVE` + 定时回收未 ACK 消息。
- **分片数变更**：投产后再改 `N` 会断序，需换队列名或等旧分片排空；无运行时热调。
