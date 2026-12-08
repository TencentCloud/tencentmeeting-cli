# tmeet event status — 查看本机 bus 守护进程状态

本文件是该命令参数的唯一定义处；报告本机 bus 守护进程的状态。输出 schema 始终包含一个长度为 0 或 1 的 `buses` 数组（每台主机最多一个 bus 实例）。仅读取本机 bus 目录与 IPC；常用于 `auth logout` 后排查残留状态。

## 用法

```bash
# 普通查询
tmeet event status --format json-pretty

# 健康检查脚本：发现 orphan / stale_owner 时退出码 2
tmeet event status --fail-on-orphan
```

## 参数

| 参数 | 类型 | 必填 | 默认值 | 说明 |
|------|------|:----:|--------|------|
| `--fail-on-orphan` | bool | — | `false` | 当存在 `orphan` 或 `stale_owner` 状态的 bus 时，以退出码 `2` 返回（默认 0），方便健康检查脚本分支处理 |

## `buses[].state` 状态机

| 状态 | 含义 | 建议操作 |
|------|------|---------|
| `running` | bus 存活且绑定到当前登录用户 | 无需处理；`consumer_count=0` 也是正常状态（所有消费者退出后 bus 会在 idle-timeout 后自行退出，不需手动 stop） |
| `stale_owner` | bus 存活但绑定到其他用户，或本机未登录 | 与原用户确认后执行 `tmeet event stop --force`，或重新以原账户登录 |
| `orphan` | bus 已退出但残留了 `bus.pid` / `bus.meta` 等磁盘文件 | 执行 `tmeet event stop --force` 清理残留 |

## 输出 `buses[]` 主要字段

| 字段 | 说明 |
|------|------|
| `state` | 状态枚举，见上表 |
| `openid_hash` | bus 绑定的 OpenID 哈希 |
| `is_active_login` | 该 bus 的 owner 是否为当前登录用户 |
| `pid` | bus 进程 PID |
| `started_at` | bus 启动时间（本地时区 RFC3339） |
| `sock` | bus 监听的 unix socket 路径 |
| `consumer_count` | 当前挂接的消费者数量（仅 `running` 时有意义） |
| `subscribed_keys` | 当前订阅的 EventKey 列表 |
| `wss.state` | 底层 WSS 链路状态（`connecting` / `steady` / `reconnecting` / `auth_failed` / `auth_expired` / `disconnected`） |
| `wss.connected_at` | WSS 建链时间（本地时区 RFC3339） |
| `wss.reconnect_count` | WSS 累计重连次数 |
| `hint` | 异常状态下的处理建议 |

## 常见错误 / 故障速查

| 现象 | 应看哪个字段 | 行动 |
|------|------------|------|
| consume 启动后无事件 | `wss.state` | `reconnecting` 等待自愈；`auth_failed` / `auth_expired` 需重登；`disconnected` 观察 stderr `[source]` |
| `event stop` 返回 `refused` | `results[].consumer_count` | 有活跃消费者：先 Ctrl-C 关闭所有 `consume`，或加 `--force`（先与用户确认） |
| `status` 显示 `orphan` | `buses[].state` | `tmeet event stop --force` 清理 |
| 换账号后 `status` 显示 `stale_owner` | `buses[].openid_hash` vs 当前登录 hash | 与原账号确认后 `tmeet event stop --force`，再以新账号 `consume` |
