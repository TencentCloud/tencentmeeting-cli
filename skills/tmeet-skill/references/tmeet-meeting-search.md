# tmeet meeting search — 搜索会议

本文件是该命令参数的唯一定义处；按关键词、会议号、时间范围搜索会议。所有过滤参数均为可选，可任意组合。

**当用户带关键词（会议主题/创建人/备注）查会议时用本命令，而非在 `list` 上硬塞关键词。**

## 用法

```bash
# 按主题关键词搜索
tmeet meeting search --query "周例会" --query-field subject

# 按创建者昵称搜索
tmeet meeting search --query "张三" --query-field creator

# 按会议号精确搜索
tmeet meeting search --meeting-code "931945029"

# 按时间范围搜索
tmeet meeting search \
  --start "2026-04-01T00:00+08:00" \
  --end "2026-04-30T23:59+08:00"

# 关键词 + 时间范围组合
tmeet meeting search \
  --query "项目评审" --query-field subject \
  --start "2026-04-01T00:00+08:00" \
  --end "2026-04-30T23:59+08:00"

# 翻下一页
tmeet meeting search \
  --query "项目评审" \
  --page-token "<next_page_token>" --page-size 30
```

## 参数

| 参数 | 类型 | 必填 | 默认值 | 说明 |
|------|------|------|--------|------|
| `--query <text>` | string | 否 | — | 搜索关键词 |
| `--query-field <f>` | string | 否 | `all` | `--query` 的搜索字段：`subject`-会议主题；`creator`-创建者昵称/备注名；`note`-用户对会议的备注；`all`-搜索所有字段 |
| `--meeting-code <code>` | string | 否 | — | 按会议号过滤（精确匹配，仅数字，无短横线） |
| `--start <time>` | string | 否 | 当前时间往前 30 天 | 搜索时间窗下限（ISO 8601）。匹配条件：会议预约开始时间、实际开始时间或当前用户加入时间任一落在窗口内；**与 `--end` 均未传时，服务端默认取「当前时间往前 30 天」** |
| `--end <time>` | string | 否 | 当前时间往后 30 天 | 搜索时间窗上限（ISO 8601），语义同上；**与 `--start` 均未传时，服务端默认取「当前时间往后 30 天」**（`meeting search` 支持搜未来已安排的会议，与仅能查历史的 `list-ended` / `record search` 不同） |
| `--page-token <token>` | string | 否 | — | 分页游标，首页不传；翻页时传入上一次响应的 `next_page_token` |
| `--page-size <n>` | int | 否 | `30` | 每页大小，默认 30，最大 30 |

> **`meeting search` vs `record search` 的分流**：按**会议级线索**（会议主题 / 创建人 / 会议号）找会议或其录制 → `meeting search` / `meeting get`；按**录制内容**检索（逐字稿 / 纪要关键词）→ `record search`（见 `tmeet record search`）。

> **默认时间窗**：未同时提供 `--start` / `--end` 时，服务端默认返回**当前时间前后各 30 天**范围内的会议（即 `[now-30d, now+30d]`，既含最近 30 天已发生的会议，也含未来 30 天内已安排的会议）。若用户需要查询 30 天以前的历史会议（如「上季度的会」「今年 3 月的会」）或 30 天以后的未来会议，必须显式传入 `--start` / `--end`，否则会漏召回。

## 常见错误

| 现象 | 处理 |
|------|------|
| 显式传了 `--meeting-code` 且报错表示会议号无效 / 会议不存在 | 请用户检查会议号是否正确（一般为 9-12 位数字），**不要再尝试其他查询操作** |
