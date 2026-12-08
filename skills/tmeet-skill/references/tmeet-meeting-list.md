# tmeet meeting list — 获取待开始/进行中的会议列表

本文件是该命令参数的唯一定义处；按时间范围列未结束的会议。**不接收关键词筛选**，带关键词找会议用 `tmeet meeting search`。

## 用法

```bash
# 查询所有待开始/进行中的会议列表（不限时间范围）
tmeet meeting list

# 按时间范围查询
tmeet meeting list \
  --start "2026-04-01T00:00:00+08:00" \
  --end "2026-04-30T23:59:59+08:00"

# 展示所有子会议
tmeet meeting list --show-all-sub 1

# 分页查询（翻下一页）
tmeet meeting list --page-token "<next_page_token>" --page-size 20
```

## 参数

| 参数 | 必填 | 默认值 | 说明 |
|------|------|--------|------|
| `--start <time>` | 否 | — | 查询起始时间（ISO 8601，含时区） |
| `--end <time>` | 否 | — | 查询结束时间（ISO 8601，含时区） |
| `--show-all-sub <n>` | 否 | `0` | 展示所有子会议：`0`-不展示，`1`-展示 |
| `--page-token <token>` | 否 | — | 分页游标，首页不传；后续翻页传入上一次响应的 `next_page_token` |
| `--page-size <n>` | 否 | `20` | 每页数量，默认 20，最大 20 |
