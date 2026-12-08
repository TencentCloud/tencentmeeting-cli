# tmeet minutes search — 搜索元宝笔记

本文件是该命令参数的唯一定义处；按关键词、时间范围搜索元宝笔记。所有过滤参数均为可选，可任意组合。

## 用法

```bash
# 按关键词搜索
tmeet minutes search --query "季度目标"

# 按时间范围搜索
tmeet minutes search \
  --start "2026-04-01T00:00+08:00" \
  --end "2026-04-30T23:59+08:00"

# 关键词 + 时间范围组合搜索
tmeet minutes search \
  --query "项目评审" \
  --start "2026-04-01T00:00+08:00" \
  --end "2026-04-30T23:59+08:00"

# 翻下一页
tmeet minutes search \
  --query "项目评审" \
  --page-token "<next_page_token>" --page-size 20
```

## 参数

| 参数 | 类型 | 必填 | 默认值 | 说明 |
|------|------|------|--------|------|
| `--query <text>` | string | 否 | — | 搜索关键词，最多 50 字 |
| `--start <time>` | string | 否 | 最近 1 年起点 | 搜索时间下界（ISO 8601，如 `2026-03-12T14:00+08:00`）；未传时默认取「当前时间往前推 1 年」 |
| `--end <time>` | string | 否 | 当前时间 | 搜索时间上界（ISO 8601，如 `2026-03-12T14:00+08:00`）；未传时默认取当前时间 |
| `--page-token <token>` | string | 否 | — | 分页游标，首页不传；翻页时传入上一次响应的 `next_page_token` |
| `--page-size <n>` | int | 否 | `20` | 每页大小，默认 20，最大 50 |

> **时间匹配为 OR 宽容策略**：元宝笔记开启时间 / 会议预约开始时间 / 会议实际开始时间**任一** ∈ `[start, end]` 即命中。因此可能召回「预约时间在区间外、但实际开始在区间内」的会议，属正常，不必反复缩放时间窗。约束：`start < end`；跨度 ≤ 1 年；`start` 距当前 ≤ 1 年。违反会直接报错。

> **默认时间窗**：未同时提供 `--start` 与 `--end` 时，服务端默认返回最近 1 年内的元宝笔记。若用户需要查询超过 1 年前的历史元宝笔记，必须显式传入 `--start` / `--end`（受「`start` 距当前 ≤ 1 年」约束，超范围会直接报错）。

> **支持按发言人检索**：`--query` 会匹配 `short_summaries` 的 `speakers[]` 字段，因此「张三在会上提过什么」「@小楠说了什么」可直接用 `minutes search --query "张三"`。⚠️ 命中的是 AI 总结片段而非发言原话，回复时须标注「非原话」；用户要逐字原话仍须走 `record content --action transcript`（按单文件）或 `record content --action paragraphs`（带说话人与时间戳）。

## 响应字段

| 字段 | 类型 | 说明 |
|------|------|------|
| `total_count` | int | 命中总数 |
| `has_more` | bool | 是否有下一页 |
| `next_page_token` | string | 下一页游标（`has_more=false` 时不返回） |
| `minutes[]` | array | 元宝笔记列表，按创建时间倒排 |
| `minutes[].minute_id` | string | 元宝笔记唯一标识（**供 `get --minute-id` 使用**） |
| `minutes[].meeting_id` | string | 会议 ID（周期级）⚠️ **内部标识，严禁向用户展示，对用户一律用 meeting_code** |
| `minutes[].subject` | string | 所属会议主题 |
| `minutes[].minute_start_time` | string | 元宝笔记开始时间（ISO 8601） |
| `minutes[].q_fields` | array? | 命中字段：overview/summary_points/todos/short_summaries |
| `minutes[].snippets[]` | array? | 命中片段：`source` / `timestamp` / `text`（关键词用 `<mark>` 包裹，前后文约 150 字符，每条结果最多 3 个） |

> **与 `record search` 的区别**：`minutes search` 搜元宝笔记文本（overview/summary_points/todos/short_summaries）；`record search --query-field transcript_content` 搜录制逐字稿。两者检索范围不同，按用户要的元宝笔记类型选择。
