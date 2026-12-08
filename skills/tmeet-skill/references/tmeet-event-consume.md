# tmeet event consume — 订阅事件并按 NDJSON 流式输出

本文件是该命令参数的唯一定义处；订阅指定 EventKey 的事件流，每条事件以一行 NDJSON 写入 stdout。底层 bus 未运行时会自动 fork 一个出来。

> **单 EventKey 限制**：`--event-id` 只接受单个 EventKey。

- [用法](#用法)
- [参数](#参数)
- [I/O 输出契约](#io-输出契约)
- [事件流的常识约束](#事件流的常识约束)
- [运行模式](#运行模式)
- [stdin EOF 与后台运行契约](#stdin-eof-与后台运行契约)
- [stdout 默认输出形态](#stdout-默认输出形态)
- [stderr 控制面诊断](#stderr-控制面诊断)
- [常见错误](#常见错误)

## 用法

```bash
# 仅取一条：下一场会一开就退出，jq 投影出会议号 / 主题 / 开始时间
tmeet event consume --event-id meeting.started --max-events 1 --quiet \
  --jq '.[0].meeting_info | {meeting_code, subject, start_time}'

# 有界批处理：仅消费 3 条事件后退出
tmeet event consume --event-id meeting.started --max-events 3

# 有界批处理：30 秒内若没事件也退出
tmeet event consume --event-id meeting.end --timeout 30s

# 用 --param 缩小订阅范围到指定 meeting_id（当前唯一可用的 --param key）
tmeet event consume --event-id meeting.started --param meeting_id=6953553464429888300

# 用 jq 投影只输出 meeting_id 和 subject
# 注意：meeting.started / meeting.end 的 jq_root_path 是 .payload，
# 即 jq 的输入根 . 已经是 payload 数组本身（长度恒为 1），
# 必须用 .[0] 取首元素后再下钻字段。
tmeet event consume --event-id meeting.started \
  --jq '.[0].meeting_info | {meeting_id, subject}'

# 后台归档（无界，脱离当前会话）：事件按 <trace_id>.json 落盘。
# 如需父进程在拉起后确认订阅已生效，请按下方「Agent 父进程契约」阻塞读 stderr 等 [event] ready，不要 sleep。
nohup tmeet event consume --event-id meeting.started \
  --output-dir ./meeting_events \
  --quiet >/dev/null 2>./meeting_events.stderr.log &
echo $! > ./meeting_events.pid
```

## 参数

| 参数 | 类型 | 必填 | 默认值 | 说明 |
|------|------|:----:|--------|------|
| `--event-id` | string | ✅ | — | 要订阅的 EventKey（必须为 `event list` 中已注册的 key）；只接受单个 EventKey |
| `--param` | strings | — | — | 形如 `key=value` 的订阅过滤参数，可重复传入；可用 key 由 `event schema <key>.params_schema` 给出，未知 key 会以退出码 1 拒绝 |
| `--max-events` | int | — | `0` | 累计接收到 N 条事件后退出，`0` 表示不限制；负数被拒绝 |
| `--timeout` | duration | — | `0` | 自 ready 标记起 N 时长后退出，`0` 表示不限制（如 `30s`、`5m`、`1h`）；负数被拒绝 |
| `--quiet` | bool | — | `false` | 抑制信息型 stderr 输出；ready / exit / WARN / 握手失败仍会输出 |
| `--output-dir` | string | — | — | 额外把每条事件写入 `<output-dir>/<trace_id>.json`（**每事件一个文件、多行缩进 JSON**，shape 同 stdout；**不受 `--jq` 影响**、始终为完整事件，适合审计与后台归档）；**仅允许相对路径**，不允许 `..` 段；目录不存在会自动创建（权限 0700）；单条事件写入失败仅 stderr `WARN`，不中断订阅 |
| `--jq` | string | — | — | gojq 表达式：返回 null / 无结果则丢弃该事件，否则其输出替换默认的 NDJSON 行；编译期失败会在 fork bus 之前拒绝（不会打印 ready 标记） |

> **关于 `--param` 的现状提醒**：当前所有 EventKey（`meeting.started` / `meeting.end`）的 `params_schema` **只接受 `meeting_id` 一个 key**，许多其它可能的筛选维度（`subject` / 创建人 / 会议类型 等）**不可用 `--param`**。需下推筛选请用 `--jq`。

## I/O 输出契约

- **stdout / stderr 分离**：业务事件只写 stdout（NDJSON 每行一条），所有诊断 / 状态 / 告警仅写 stderr。
- **bare JSON，无信封**：`event` 子命令族输出均为 bare JSON，**不含** `{trace_id, message, data}` 信封，也**不走 `--compact`**。需要裁字段就用 `--jq` 投影。
- **ready 标记**：握手完成并就绪后，stderr 输出一行 `[event] ready event_key=<key>`，即使 `--quiet` 也不被屏蔽。
- **退出标记**：退出时 stderr 输出 `[event] exited — received <N> event(s) in <duration> (reason: <reason>)`，`reason` 取 `limit` / `timeout` / `signal` / `shutdown`。
- **退出码**：`0` 正常退出；`1` 致命错误（Hello 被拒、未知 EventKey、IO 错误、订阅失败）。`2` 不由本命令返回 —— 仅 `event status --fail-on-orphan` 与 `event stop` 在 `refused` / `errored` 状态返回。
- **`--output-dir` 仅允许相对路径**，不允许 `..` 段；目录不存在会自动创建（权限 0700）。

### `--jq` 投影要点

以 `event schema <key>` 返回的 `jq_root_path` 为准拼表达式，不要凭字段名猜根路径 —— **根路径错了不报错，只会静默丢事件**。当前 `meeting.started` / `meeting.end` 的 `jq_root_path` 是 `.payload`，且 `payload` 本身是数组（长度恒为 1）：必须先用 `.[0]` 取首元素再下钻，如 `.[0].meeting_info.subject`，**不能**写成 `.payload.subject` 或 `.meeting_info.subject`。

## 事件流的常识约束

`event consume` 是**长跑 + 异步**命令，无论调用方以何种方式使用订阅数据，都需满足以下约束：

- **`trace_id` 不是去重键**：仅用于单次推送的链路追踪；服务端已做事件去重，Agent **不需**再自行在端内去重。
- **事件流不回放历史**：consume 重启后不会补送过去的事件。查"现在哪些会在开"请用 `meeting list`（快照），查"历史已结束会议"请用 `meeting list-ended`，**不要**用 `event consume` 替代。
- **时间字段单位混用陷阱**：`payload[0].meeting_info.start_time` / `end_time` 为**秒级** Unix 时间戳；`operate_time` 为**毫秒级**——单位不同，比较 / 排序前**必须**统一，且展示时转成用户时区可读字符串。
- **异常事件的处理口径**：
  - stderr 出现 `[source] ...: auth_expired` → 该 consume 会以退出码 1 退出；告诉用户"登录态已过期，请重新 `tmeet auth login`"，**不要**把 `auth_expired` 字面抛给用户；
  - stderr 出现 `[event] WARN dropped <N> event(s) ...` → 提示用户丢弃条数 + 可能原因（上游抖动），询问是否重订；
  - stderr 出现 `[event] WARN subscribe failed key=... code=...` 后退出码 1 → **不要静默重试**，把 `code` 呈现给用户并询问下一步。

## 运行模式

| 模式 | 触发 | 退出 |
|------|------|------|
| 有界（批处理） | `--max-events` 或 `--timeout` 任一为正 | 首次满足条件即退出（退出码 0，`reason: limit` / `timeout`） |
| 无界（常驻） | 两者都不传或都为 0 | 仅在收到 SIGINT/SIGTERM 或 `tmeet event stop` 关闭 bus 时退出 |

## stdin EOF 与后台运行契约

> **一句话**：`tmeet event consume` **完全不读 stdin**——**有界（`--max-events` / `--timeout` 任一 > 0）和无界（两者都为 0）两种模式下，stdin EOF 都不会触发退出**。`nohup`、`</dev/null`、`setsid`、脱离终端、SSH 断链均**安全**，不需要用 `< <(tail -f /dev/null)` 之类的保活 trick。

| 模式 | stdin EOF 行为 |
|------|---------------|
| 有界（bounded）| stdin EOF → **忽略**，按 `--max-events` / `--timeout` 达标退出 |
| 无界（unbounded）| stdin EOF → **忽略**，仅 SIGINT/SIGTERM 或 `tmeet event stop` 才终止 |

**无界模式的正确退出手段**：SIGINT/SIGTERM（`kill <pid>` 默认发 SIGTERM，consume 会走完 Bye 帧后 `reason: signal` 退出）或 `tmeet event stop`（可能同时影响其他 consumer，需按红线走确认）。**不要 `kill -9`**。

### Agent 父进程契约（拉起 `event consume` 的调用方须知）

Agent 或脚本把 `event consume` 作为 subprocess 拉起时，**判断"订阅是否真的就绪"必须走 stderr 阻塞读，不要 sleep**：

- **正确**：父进程按行读取 subprocess 的 stderr，**阻塞**直到读到 `[event] ready event_key=<key>`（`--quiet` 也不会屏蔽这一行）——ready 标记之后才认为订阅生效，可以继续下一步。若 stderr 提前吐出 `[event] handshake failed` / `[event] bus rejected` / `[event] WARN subscribe failed` 或子进程直接退出，说明订阅失败，按下方错误处理处置。
- **错误**：拉起后 `sleep 2` 就认为订阅生效——bus 冷启动、握手、`bus rejected` / `subscribe failed` 都可能让"就绪"晚于任何固定睡眠时长，事件流会有静默丢失窗口。

**推荐后台落盘模板**（Agent 需要事件在后台归档、之后由调用方自行决定何时/如何呈现给用户）：

```bash
# 1) 后台拉起 consume：stdout 落文件 (--output-dir)，stderr 落到独立日志
nohup tmeet event consume --event-id <key> --output-dir ./meeting_events --quiet \
  >/dev/null 2>./meeting_events.stderr.log &
echo $! > ./meeting_events.pid

# 2) 阻塞等 ready 标记，最多 10 秒；就绪后再返回给用户 / 继续后续动作
( timeout 10 tail -n +1 -F ./meeting_events.stderr.log 2>/dev/null | \
  grep -m1 -E '^\[event\] ready ' ) || {
    echo "consume 未在 10s 内就绪，查看 ./meeting_events.stderr.log" >&2
    exit 1
  }

# 3) 收尾：停止订阅（发 SIGTERM，consume 会走 Bye 后按 reason: signal 退出）
kill "$(cat ./meeting_events.pid)"
```

- `--quiet` 不会屏蔽 `[event] ready` / `[event] WARN ...` / `[event] exited` 三种关键行，其他 info 会被压掉，正好适合后台归档。
- 同一 owner 下所有 consume 结束后，bus 会在 idle-timeout 后自行退出，**不需**额外 `event stop`。

## stdout 默认输出形态

```json
{"event":"meeting.started","trace_id":"<id>","payload":[{...}]}
```

> `payload` 为数组（长度恒为 1）；写 `--jq` 时务必 `.[0]` 取首元素，详见 `tmeet event schema` 的 `jq_root_path` 解读。

## stderr 控制面诊断

```text
[event] starting consume key=<key>
[event] bus not running, forked daemon                      # 仅在自动拉起 bus 时输出
[event] bus owner mismatch (bus=<bus_hash> consume=<self_hash>); run 'tmeet event stop --force' to clean up
[event] bus rejected EventKey "<key>" (detail: ...)         # 未知 EventKey / 底层订阅被拒
[event] handshake failed: <error> (<detail>)                # 其它 Hello 失败
[event] handshake ok bus_version=<version>
[event] ready event_key=<key>                               # 就绪标记，--quiet 也不屏蔽
[event] received trace_id=<id>                              # 每条事件一行
[source] <source>: <state> (<detail>)                       # 上游 source 状态变化
[event] WARN dropped <N> event(s) for key=<key> since unix=<ts>
[event] WARN subscribe failed key=<key> code=<code> (<detail>)
[event] WARN jq error trace_id=<id>: <err>                  # 单条 jq 运行期错，不中断订阅
[event] WARN output-dir write failed trace_id=<id>: <err>   # 落盘失败，不中断订阅
[event] read error: <err>                                   # socket 读异常，随后以退出码 1 退出
[event] exited — received <N> event(s) in <duration> (reason: <reason>)
```

## 常见错误

| 现象 | 退出码 | 典型原因 | 处置 |
|------|:------:|---------|------|
| `unknown EventKey "xxx"` | 1 | EventKey 拼写错误或未注册 | `tmeet event list` 查可用 key |
| `unknown --param key=...` | 1 | `--param` key 不在当前 EventKey 的 schema 中 | `tmeet event schema <key>` 查可用 param |
| `duplicate --param key "xxx"` | 1 | 同一个 `--param key` 重复传入 | 仅保留一次 |
| `invalid --param "xxx": expected key=value with non-empty key` | 1 | `--param` 格式错（缺 `=` / key 空） | 补齐为 `key=value` |
| `--param <key>: expected integer/boolean, got "xxx"` | 1 | 值不符合 schema 声明的类型 | 根据 `event schema` 给出的 type 修正 |
| `value "xxx" is not in allowed set [...]` | 1 | 值不在 schema 枚举集中 | 改用枚举集内的取值 |
| `--output-dir must be relative` | 1 | 传入了绝对路径 | 改为相对路径 |
| `--output-dir must not contain '..' segments` | 1 | 路径含 `..` | 去掉 `..` 段 |
| stderr 出现 `[event] WARN subscribe failed key=<key> code=<code>` 后立即退出 | 1 | 网关拒绝订阅（鉴权 / 配额 / 后端错误） | 据 `<code>` 排查；常见为账号未开通该事件订阅权限，需在腾讯会议管理后台启用 |
| ready 标记一直不出现 | — | 握手失败 / token 过期 / WSS 链路异常 | `tmeet auth status` 检查；过期则重登；网络异常时观察 stderr 的 `[source]` 状态行 |
