# tmeet minutes get — 查询元宝笔记详情

本文件是该命令参数的唯一定义处；按会议 ID、会议号或元宝笔记 ID 查询会议概览，或按 `--short-summary` 获取实时笔记。

**参数以本文档为准**：执行前无需再跑 `tmeet minutes get --help` 确认参数；仅当命令返回 `unknown flag` 类报错时，才需 `--help` 复核。

- [模式一：获取会议概览](#模式一获取会议概览)
- [模式二：获取实时笔记](#模式二获取实时笔记)
- [用法](#用法)
- [参数](#参数)

## 模式一：获取会议概览

`short-summary` 不传或为 `false` 时走此模式。

> **meeting-code 与 meeting-id 的区别**：会议号 9~12 位纯数字 → `--meeting-code`；13 位以上纯数字是会议 ID → `--meeting-id`。判定规则见 SKILL.md「会议标识」。

### 用法

```bash
# 按元宝笔记 ID 查询会议概览
tmeet minutes get --minute-id "minute_abc123"

# 按会议 ID 查询会议概览
tmeet minutes get --meeting-id "6953553464429888300"

# 按会议号查询会议概览（自动解析为 meeting-id）
tmeet minutes get --meeting-code "295150176"

# 按会议 ID + 子会议 ID 查询（周期性会议）
tmeet minutes get \
  --meeting-id "6953553464429888300" \
  --sub-meeting-id "1796860800"

# 仅获取概览和待办，不获取要点
tmeet minutes get \
  --meeting-id "6953553464429888300" \
  --summary-points=false

# 翻下一页（当一个会议有多份元宝笔记时）
tmeet minutes get \
  --meeting-id "6953553464429888300" \
  --page-token "<next_page_token>" --page-size 10
```

### 参数

| 参数 | 类型 | 必填 | 默认值 | 说明 |
|------|------|------|--------|------|
| `--minute-id <id>` | string | 三选一 | — | 元宝笔记唯一标识；来自 `minutes search` 或上次 `get` 响应的 `minutes[].minute_id`。**已有时直接用，最省调用** |
| `--meeting-id <id>` | string | 三选一 | — | 会议 ID（13 位以上） |
| `--meeting-code <code>` | string | 三选一 | — | 会议号（9~12 位） |
| `--sub-meeting-id <id>` | string | **周期会必填** | — | 子会议 ID。非周期会议不传；**周期性会议必须传入以定位具体子实例**，否则返回该周期会下全部元宝笔记（可能上百条），无法满足「其中一场」类诉求 |
| `--overview` | bool | 否 | `true` | 是否获取会议概览 |
| `--summary-points` | bool | 否 | `true` | 是否获取要点 |
| `--todos` | bool | 否 | `true` | 是否获取待办 |
| `--page-token <token>` | string | 否 | — | 分页游标，首页不传；翻页时传入上一次响应的 `next_page_token` |
| `--page-size <n>` | int | 否 | `10` | 每页大小，默认 10，最大 30 |

### 三选一速查

| 用户给的 / 手头已有的 | 选用参数 | 判断依据 |
|---------|---------|---------|
| **已有 `minute_id`**（来自 `search` 或上次 `get`） | `--minute-id` | **优先用，直接取单份，最省调用** |
| 9~12 位纯数字的会议号 | `--meeting-code` | 位数 9~12 |
| 13 位以上数字字符串的会议唯一标识 | `--meeting-id` | 位数 ≥13 |
| 用户说「其中一场 / 这周那场 / 上周那场」+ 周期会 | `--meeting-id` + **`--sub-meeting-id`** | **必须定位到子实例**，否则会返回全部子会议元宝笔记 |

> **位数不符时不要猜**：如果用户给的数字位数不符合上述规则（如只给了 5 位），**不要自行选用参数、不要补位、不要拿它依次试三种参数**，应先问用户澄清完整的会议号或会议 ID。

### 响应字段

| 字段 | 类型 | 说明 |
|------|------|------|
| `meeting_id` | string | 会议 ID ⚠️ **内部标识，严禁向用户展示，对用户一律用 meeting_code** |
| `subject` | string | 会议主题 |
| `minutes[]` | array | 元宝笔记列表，按创建时间倒排；周期性会议或同一会议多次入会时，会有多个元宝笔记 |
| `minutes[].minute_id` | string | 元宝笔记唯一标识 |
| `minutes[].created_at` | string | 元宝笔记创建时间（ISO 8601） |
| `minutes[].overview` | string | 概览，≤100 字，1 句话，主题 + 议题 + 结论 |
| `minutes[].summary_points` | string | 议题总结（全文） |
| `minutes[].todos[]` | array | 待办事项，会后需要执行的项 |
| `has_more` | bool | 是否有下一页 |
| `next_page_token` | string | 下一页游标（末页时为空） |

## 模式二：获取实时笔记

通过 `--short-summary` 获取实时笔记，**必须提供 `--minute-id`**（元宝笔记唯一标识）。命令会自动循环分页拉取（使用返回的 `next_page_token` 不断请求下一页，直到 `has_more=false`），最终合并所有 items 一次性输出。

> ⚠️ **实时笔记最多返回 100 条**：超出部分不会返回。当 `total_count > 100` 或已取满 100 条时，**必须告知用户**「本次会议实时笔记较长，已展示前 100 条，完整内容请前往腾讯会议客户端查看」，**不得默认已取全**、不得在未告知的情况下基于残缺内容做总结或写周报。

### 用法

```bash
# 获取全量实时笔记（自动循环翻页）
tmeet minutes get --short-summary --minute-id "minute_abc123"

# 指定每页大小
tmeet minutes get --short-summary --minute-id "minute_abc123" --page-size 200

# 从指定 page-token 开始拉取全量
tmeet minutes get --short-summary --minute-id "minute_abc123" \
  --page-token "<next_page_token>"

# 两步链：只有会议号时取实时笔记
# ① 先用会议号取会议概览，拿到 minute_id
tmeet minutes get --meeting-code "295150176"
# ② 再用 minute_id 取实时笔记
tmeet minutes get --short-summary --minute-id "<①返回的 minutes[].minute_id>"
```

### 参数

| 参数 | 类型 | 必填 | 默认值 | 说明 |
|------|------|------|--------|------|
| `--short-summary` | bool | 是 | `false` | 设为 `true` 表示获取实时笔记 |
| `--minute-id <id>` | string | 是 | — | 元宝笔记唯一标识（来自 `minutes search` 响应的 `minutes[].minute_id`，或 `minutes get` 会议概览响应的 `minutes[].minute_id` 字段） |
| `--page-token <token>` | string | 否 | — | 起始分页游标，不传则从第一页开始 |
| `--page-size <n>` | int | 否 | `100` | 每页大小，默认 100，最大 300 |

### 响应字段

| 字段 | 类型 | 说明 |
|------|------|------|
| `minute_id` | string | 元宝笔记 ID |
| `items` | array | 实时笔记记录列表 |
| `items[].timestamp` | string | 时间戳（MM:SS，相对会议开始时间的偏移） |
| `items[].speakers` | array | 发言人展示名列表 |
| `items[].content` | string | 总结内容 |
| `total_count` | int | 总记录数 |
| `has_more` | boolean | 是否有更多记录 |
| `next_page_token` | string | 下一页游标 |

## 常见错误

| 现象 | 处理 |
|------|------|
| `--meeting-code` 报错表示会议号无效 / 会议不存在 | 会议号无效即停，格式见 SKILL.md「会议标识」；**不换值重试、不改用 `--meeting-id` 或其他参数继续试** |
