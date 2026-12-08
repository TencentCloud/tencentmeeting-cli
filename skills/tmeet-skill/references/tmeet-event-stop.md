# tmeet event stop — 停止本机 bus 守护进程

本文件是该命令参数的唯一定义处；请求 bus 守护进程退出。默认走优雅关闭；存在活跃消费者、`orphan` 或 `stale_owner` 时用 `--force` 强制清理；常用于 `auth logout` 之后清理残留状态。

> ⚠️ **写操作 / 高风险**：`event stop --force` 会**驱逐所有活跃消费者**并清理磁盘残留，调用前必须先向用户展示影响（当前 `consumer_count` 与受影响的 EventKey）并获得用户确认。

## 用法

```bash
# 优雅关闭：有活跃消费者时会拒绝（退出码 2）
tmeet event stop

# 强制关闭：驱逐活跃消费者；或清理 orphan / stale_owner
tmeet event stop --force

# 自定义优雅等待时长
tmeet event stop --timeout 5s
```

## 参数

| 参数 | 类型 | 必填 | 默认值 | 说明 |
|------|------|:----:|--------|------|
| `--force` | bool | — | `false` | 跳过"还有活跃消费者"的拒绝保护；强制清理 `orphan` / `stale_owner` 状态；并在磁盘上清除残留的 `bus.pid` / `bus.meta` / `bus.sock` |
| `--timeout` | duration | — | `10s` | 等待 bus 优雅退出的最长时间，超时后若加 `--force` 会自动转入清理 |

## `results[].state` 状态与退出码

| 状态 | 含义 | 退出码 |
|------|------|:------:|
| `stopped` | bus 已退出（优雅 / 强制清理均归此类） | `0` |
| `no_bus` | 磁盘与运行时均无 bus，相当于 no-op | `0` |
| `refused` | 有活跃消费者 / 检测到 `stale_owner` / `orphan` 且未加 `--force` | `2` |
| `errored` | 优雅关闭超时且未加 `--force`，或强制清理失败 | `2` |

## 输出 `results[]` 主要字段

| 字段 | 说明 |
|------|------|
| `state` | 见上表 |
| `openid_hash` | 被操作 bus 的 owner 哈希 |
| `pid` | bus 进程 PID |
| `consumers_evicted` | 退出时被驱逐的消费者数量（`stopped` 时有意义） |
| `consumer_count` | 拒绝时的活跃消费者数量（`refused` 时有意义） |
| `forced` | 是否走了 `--force` 分支 |
| `socket_cleaned` | 是否清理了 `bus.sock` |
| `elapsed_ms` | 优雅关闭耗时（毫秒） |
| `hint` | 建议的后续操作 |

## 常见错误

| 现象 | 处理 |
|------|------|
| 返回 `refused`（退出码 2） | 有活跃消费者或存在 stale_owner/orphan；先查 `event status` 展示影响，取得用户确认后再 `--force` |
| 返回 `errored`（退出码 2） | 优雅关闭超时或强制清理失败；按 `hint` 处理，不盲目重复调用 |
