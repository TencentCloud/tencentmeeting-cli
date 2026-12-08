# tmeet meeting list-ended — 获取已结束会议列表

本文件是该命令参数的唯一定义处；按时间范围列已结束的会议，**响应含每条录制的权限状态**，是**全量**清点录制的入口。

## 用法

```bash
# 查询所有已结束会议
tmeet meeting list-ended

# 按时间范围查询已结束会议
tmeet meeting list-ended \
  --start "2026-04-01T00:00:00+08:00" \
  --end "2026-04-30T23:59:59+08:00"

# 分页查询（使用 page-token）
tmeet meeting list-ended \
  --start "2026-04-01T00:00:00+08:00" \
  --end "2026-04-30T23:59:59+08:00" \
  --page-token "<next_page_token>" \
  --page-size 30
```

## 参数

| 参数 | 必填 | 默认值 | 说明 |
|------|------|--------|------|
| `--start <time>` | 否 | 最近 30 天起点 | 查询起始时间（ISO 8601，含时区）；未传时默认取「当前时间往前推 30 天」。**与 `--end` 的区间不得超过 90 天**，超出返回 `190004` |
| `--end <time>` | 否 | 当前时间 | 查询结束时间（ISO 8601，含时区）；未传时默认取当前时间。**与 `--start` 的区间不得超过 90 天**，超出返回 `190004` |
| `--page-token <token>` | 否 | — | 分页游标，首页不传；后续翻页传入上一次响应的 `next_page_token` |
| `--page-size <n>` | 否 | `30` | 每页数量，默认 30，最大 30 |
| `--page <n>` | 否 | — | ⚠️ **已弃用**：页码（从 1 开始），请改用 `--page-token` |

> **⚠️ 90 天区间上限**：`--start` 与 `--end` 的跨度**超过 90 天时返回 `190004`**，需查更长时间范围时，**主动拆成多个 ≤90 天的区间顺序查询**，不要先撞错误再拆。拆段时相邻区间的端点应连续（前段 `--end` = 后段 `--start`），避免漏查。

> **默认时间窗**：未同时提供 `--start` / `--end` 时，服务端默认返回最近 30 天内的已结束会议（以当前时间为终点向前推 30 天）。若用户需要查询 30 天以前的历史会议（如「上季度的会」「今年 3 月的会」等），必须显式传入 `--start` / `--end`，否则会漏召回。

## 响应关键字段

`meeting list-ended` 的响应结构与 `meeting get` 一致，`meeting_info_list[].records[]` 同样含 `permission_status` / `state` / `record_file_id` / `url` 等字段。**批量查询录制时无需逐场调 `meeting get`，一步获取。**

> **与 `record search` 的区别**：`record search` 仅返回当前用户有权限且有留痕的录制，**不含顶层 `permission_status` / `url`**，但一次调用就能拿到可读文件并说明有无内容，适合作为内容类诉求的**第一步**；`list-ended` 返回 `meeting_info_list[].records[]`，每条**含** `permission_status` / `record_file_id` / `url`，能捅出无权限、转码中、无留痕的场次，但需逐页拉会议再逐场读内容。选型：先 `record search` 快速交付，用户要全量或结果对不上才用 `list-ended` 补齐。

> **分页**：当 `has_more` 为 `true` 或 `next_page_token` 非空时，使用 `--page-token` 翻页获取完整列表。首次查询不传 `--page-token`，翻页时传入上一次响应的 `next_page_token`。`meeting list-ended` 支持 `--page-token` / `--page-size` 分页参数（注意：`meeting get` **不支持**分页参数）。

## 常见错误

| 现象 | 处理 |
|------|------|
| `190004` | 时间区间超过 90 天，拆成多个 ≤90 天的连续区间分别查询 |
