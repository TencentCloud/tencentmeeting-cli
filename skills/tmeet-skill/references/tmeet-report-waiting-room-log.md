# tmeet report waiting-room-log — 获取等候室成员列表

本文件是该命令参数的唯一定义处；获取等候室成员记录。**只读**。

> ⚠️ **适用场景**：本命令仅会议创建者/主持人/联席主持人可调用，若收到相关提示，无需重试直接告知用户。

返回的 `open_id` / `ms_open_id` 是 `control waiting-room` 的合法成员来源之一。

## 用法

```bash
# 获取等候室成员列表
tmeet report waiting-room-log --meeting-id "100000000"

# 分页获取（翻下一页）
tmeet report waiting-room-log \
  --meeting-id "100000000" \
  --page-token "<next_page_token>" \
  --page-size 100
```

## 参数

| 参数 | 必填 | 默认值 | 说明 |
|------|------|--------|------|
| `--meeting-id <id>` | ✅ | — | 会议 ID |
| `--page-token <token>` | 否 | — | 分页游标，首页不传；后续翻页传入上一次响应的 `next_page_token` |
| `--page-size <n>` | 否 | `100` | 每页数量，默认 100，最大 100 |
| `--page <n>` | 否 | — | ⚠️ **已弃用**：页码，请改用 `--page-token` |

## 常见错误

| 现象 | 处理 |
|------|------|
| `--meeting-id is required` | 补充 `--meeting-id` |
| `9042 无权限操作` | 告知用户仅创建者/主持人/联席主持人可调用，不重试 |
