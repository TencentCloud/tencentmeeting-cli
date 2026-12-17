# tmeet event schema — 查看 EventKey 的完整契约

本文件是该命令参数的唯一定义处；输出指定 EventKey 的参数 schema（`--param` 可用的 key）、事件 payload 的 JSON Schema、以及 jq 表达式使用的根路径。本地注册表查询。

## 用法

```bash
tmeet event schema <EventKey>
```

```bash
tmeet event schema meeting.started --format json-pretty
```

## 参数

| 参数 | 类型 | 必填 | 说明 |
|------|------|:----:|------|
| `<EventKey>` | string | ✅ | 位置参数，要查询的 EventKey；未知 key 会以退出码 1 返回并提示用 `event list` 查询 |

## 输出字段

| 字段 | 说明 |
|------|------|
| `key` | EventKey 名称 |
| `domain` | 所属 domain |
| `jq_root_path` | `--jq` 表达式的输入根：`.` 表示整个事件 `{event, trace_id, payload}`，`.payload` 表示仅 payload。`--jq` 具体写法见 [tmeet-event-consume.md](tmeet-event-consume.md#输出) |
| `params_schema` | `--param key=value` 可接受的参数定义（map），含 `type` / `required` / `description` |
| `resolved_output_schema` | 事件 payload 的 JSON Schema |

## 输出字段参考（payload 内部结构）

> 完整 JSON Schema 由本命令给出；下表为写 `--jq` / `--param` 时的速查，字段路径相对于 payload 数组首元素（jq 中即 `.[0]`）。

### `meeting.started` — 会议开始事件

| 字段路径（payload 内）| 类型 | 说明 |
|------|------|------|
| `operate_time` | integer | 毫秒级事件操作时间戳 |
| `operator.userid` / `open_id` / `uuid` / `user_name` / `ms_open_id` / `instance_id` | string | 操作者身份信息（同企业用户为 `userid`，OAuth 用户为 `open_id`，rooms 为 `roomsId`） |
| `meeting_info.meeting_id` | string | 会议 ID（内部标识，不展示给用户） |
| `meeting_info.meeting_code` | string | 会议号（展示给用户用这个） |
| `meeting_info.subject` | string | 会议主题 |
| `meeting_info.creator.*` | string | 创建者身份信息，字段同 operator |
| `meeting_info.meeting_type` | integer | 0:一次性 / 1:周期性 / 2:微信专属 / 4:rooms 投屏 / 5:个人会议号 |
| `meeting_info.start_time` / `end_time` | integer | **秒级**时间戳 |
| `meeting_info.meeting_create_mode` | integer | 0:普通 / 1:快速 |
| `meeting_info.meeting_create_from` | integer | 0:空 / 1:客户端 / 2:web / 3:企微 / 4:微信 / 5:outlook / 6:restapi / 7:腾讯文档 / 8:Rooms 智能录制 |

**支持的 `--param`**：

| key | 类型 | 必填 | 说明 |
|------|------|:----:|------|
| `meeting_id` | string | — | 仅推送该 `meeting_id` 的事件；不传则接收本账号名下所有会议 |

### `meeting.end` — 会议结束事件

字段同 `meeting.started`，**额外**包含：

| 字段路径（payload 内）| 类型 | 说明 |
|------|------|------|
| `meeting_end_type` | integer | 0:主动结束 / 1:最后一人离开且超时 / 2:无人且超时 / 3:无人且未到结束时间 |

**支持的 `--param`**：同 `meeting.started`（仅 `meeting_id`）。

## 常见错误

| 现象 | 处理 |
|------|------|
| 未知 key（退出码 1） | 用 `tmeet event list` 查询可用 EventKey |
