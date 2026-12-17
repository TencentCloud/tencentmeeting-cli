# tmeet record search — 找/搜录制

本文件是该命令参数的唯一定义处；统一查询**已有权限**的录制，无关键词也可用。

**在检索入口中的定位**：内容类诉求的默认第一步。一次调用即返回可直接读内容的 `records[].record_file_id`，并附 `has_transcript_content` / `has_smart_minutes` 判断该场有无内容。因为只覆盖**有权限且有留痕**的录制，交付时必须说明覆盖范围；需要全量（含无权限、无留痕的场次）时改用 `meeting list-ended`。

**默认只查最近 30 天。** 用户指定更早或明确的时间范围时，同时填写 start/end，避免依赖单边时间参数的默认行为。不能把默认窗口未命中当作全部历史无结果。

## 用法

```bash
# 最近 30 天内按逐字稿关键词检索
tmeet record search --query "季度目标" --query-field transcript_content

# 指定更早时间段；按需增加会议范围或文件类型
tmeet record search --start "2026-07-01T00:00+08:00" --end "2026-07-31T23:59:59+08:00" --file-type video

# 同一逐字稿检索继续下一页，保留原筛选条件
tmeet record search --query "季度目标" --query-field transcript_content --page-size 30 --page-token "<next_page_token>"

# 过滤周期性会议中某一场子会议的录制（必须同时传 --meeting-id 或 --meeting-code）
tmeet record search --meeting-id "6953553464429888300" --sub-meeting-id "1796860800"
```

## 参数

| 参数 | 必填 | 默认值 | 说明 |
|------|------|--------|------|
| `--query <text>` | 否 | — | 关键词，最大长度 50 |
| `--query-field <f>` | 否 | `all` | `subject`-录制主题；`creator`-创建者昵称/备注；`transcript_content`-逐字稿；`smart_minutes`-纪要和待办；`timeline`-时间轴；`todo`-待办；`all`-全部 |
| `--file-type <t>` | 否 | `all` | `video`、`audio`、`transcript`、`upload`、`external`、`all` |
| `--meeting-id <id>` | 否 | — | 会议 ID 过滤 |
| `--meeting-code <code>` | 否 | — | 会议号精确过滤 |
| `--sub-meeting-id <id>` | 否（但**必须配合 `--meeting-id` 或 `--meeting-code`** 使用） | — | 周期性会议子会议 ID；仅返回该场子会议下的录制。单独传入而未同时指定会议时，CLI 直接返回参数错误 |
| `--start <time>` | 否 | 与 end 均省略时为最近 30 天起点 | 开始时间，ISO 8601 |
| `--end <time>` | 否 | 与 start 均省略时为当前时间 | 结束时间，ISO 8601；与 start 同传时须晚于 start |
| `--page-token <token>` | 否 | — | 首页不传；续页复制该查询返回的 token |
| `--page-size <n>` | 否 | `30` | 最大 30 |

## 常见错误

| 现象 | 处理 |
|------|------|
| 显式传了 `--meeting-code` 且报错表示会议号无效 / 会议不存在 | 会议号无效即停，格式见 SKILL.md「会议标识」；**不换值重试、不改用其他查询操作兜底** |
| 空结果 | 先检查时间范围与查询字段，说明覆盖范围；不盲目换词，也不自动申请权限 |
| token 缺失、不前进或结束信号冲突 | 按 SKILL.md「参数规范 → 分页」停止核对，不宣称已读完 |
