# tmeet event consume — 订阅事件（NDJSON 流）

本文件是该命令参数的唯一定义处；订阅单个 EventKey 的事件流，每条事件以一行 NDJSON 写入 stdout。

> 调用前先跑 `tmeet event schema <key>`，确认可用的 `--param` 与 payload 字段，不要凭猜测拼 `--jq` / `--param`。

## 用法（按场景选一种）

```bash
# 1) 取一条就退出：下一场会开始即返回，投影出关键字段
tmeet event consume --event-id meeting.started --max-events 1 --quiet \
  --jq '.[0].meeting_info | {meeting_code, subject, start_time}'

# 2) 有界批处理：收满 3 条，或 30 秒到期，先满足者退出
tmeet event consume --event-id meeting.end --max-events 3 --timeout 30s

# 只订阅某一场会
tmeet event consume --event-id meeting.started --param meeting_id=<meeting_id>
```

```bash
# 3) 后台常驻归档：落盘 → 阻塞等 ready → 用完 kill 结束
nohup tmeet event consume --event-id <key> --output-dir ./meeting_events --quiet \
  >/dev/null 2>./meeting_events.stderr.log &
echo $! > ./meeting_events.pid

( timeout 10 tail -n +1 -F ./meeting_events.stderr.log 2>/dev/null | \
  grep -m1 -E '^\[event\] ready ' ) || {
    echo "consume 未在 10s 内就绪，查看 ./meeting_events.stderr.log" >&2
    exit 1
  }

# 结束订阅
kill "$(cat ./meeting_events.pid)"
```

不传 `--max-events` / `--timeout`（或都为 0）即为常驻模式，只能靠 `kill <pid>` 结束。

## 参数

| 参数 | 类型 | 必填 | 默认值 | 说明 |
|------|------|:----:|--------|------|
| `--event-id` | string | ✅ | — | 要订阅的 EventKey，仅接受单个；可用值见 `event list` |
| `--param` | strings | — | — | `key=value` 订阅过滤，可重复；可用 key 见 `event schema <key>`。当前只支持 `meeting_id`，其他维度的筛选用 `--jq` |
| `--max-events` | int | — | `0` | 收到 N 条后退出，`0` 不限 |
| `--timeout` | duration | — | `0` | 就绪后经过该时长退出（如 `30s`、`5m`），`0` 不限 |
| `--quiet` | bool | — | `false` | 压掉信息型 stderr；ready / WARN / exited 仍会输出 |
| `--output-dir` | string | — | — | 每条事件额外写入 `<dir>/<trace_id>.json`（完整事件，不受 `--jq` 影响）；仅允许相对路径，不允许 `..` |
| `--jq` | string | — | — | jq 表达式；结果为 null / 空则丢弃该事件，否则替换 stdout 输出行 |

## 输出

- **stdout**：每行一条事件，不走 `{ok, code, ...}` 统一信封，也不支持 `--compact`：

  ```json
  {"event":"meeting.started","trace_id":"<id>","payload":[{...}]}
  ```

- **`--jq` 写法**：`meeting.started` / `meeting.end` 的 jq 输入根 `.` 是 `payload` 数组（长度恒为 1），**必须先 `.[0]` 再下钻**，如 `.[0].meeting_info.subject`；写成 `.payload.xxx` 或 `.meeting_info.xxx` **不会报错，只会静默丢掉全部事件**。其他 EventKey 以 `event schema <key>` 返回的 `jq_root_path` 为准。

## 就绪与退出

- **订阅生效**：stderr 出现 `[event] ready event_key=<key>`。作为子进程拉起时必须阻塞读到这一行再继续，**不要用 sleep 代替**。
- **退出**：stderr 输出 `[event] exited — received <N> event(s) in <duration> (reason: limit|timeout|signal|shutdown)`；退出码 `0` 正常，`1` 失败。
- 命令不读 stdin，`nohup`、`</dev/null`、脱离终端都安全，无需保活技巧。
- 结束常驻订阅用 `kill <pid>`（SIGTERM）。**不要 `kill -9`**，否则会残留 bus，需要 `event stop --force` 清理。

## 异常处理

| 看到 | 处置 |
|------|------|
| stderr 含 `auth_expired` | 告诉用户"登录已过期，请重新 `tmeet auth login`"，不要把原文直接抛给用户 |
| `[event] WARN subscribe failed key=... code=<code>`，退出码 1 | 不要静默重试；把 `code` 告诉用户并询问下一步（常见原因：账号未开通事件订阅权限） |
| `[event] WARN dropped <N> event(s) ...` | 告知用户丢了 N 条（多为上游抖动），询问是否重新订阅 |
| `bus owner mismatch` | 多为切换过账号，需 `tmeet event stop --force`（写操作，先征得用户确认） |
| `unknown EventKey` | 用 `tmeet event list` 查可用 key |
| `--param` 相关报错（未知 key / 格式 / 类型 / 枚举） | 按 `tmeet event schema <key>` 的 `params_schema` 修正 |
| `--output-dir must be relative` / `must not contain '..'` | 改为不含 `..` 的相对路径 |
| ready 一直不出现 | `tmeet auth status` 检查登录态；过期则重新登录 |

## 使用注意

- `trace_id` 仅用于链路追踪，不是去重键；服务端已去重，无需自行去重。
- 时间单位不一致：`meeting_info.start_time` / `end_time` 为**秒**，`operate_time` 为**毫秒**；比较或排序前先统一，展示时转成用户时区。
- 展示时只给关键字段，会议标识用 `meeting_code`，不要展示 `meeting_id`。
