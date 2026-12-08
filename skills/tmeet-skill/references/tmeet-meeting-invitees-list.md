# tmeet meeting invitees-list — 获取会议受邀者

本文件是该命令参数的唯一定义处；获取会议已邀请用户名单。**仅会议创建者可调用**，若收到相关提示，无需重试直接告知用户。

展示成员时按 SKILL.md「响应处理规则 → 成员回显」的 `姓名（标识）` 格式；严禁用 open_id / ms_open_id / userid / 邮箱前缀 / 花名 替代姓名。

## 用法

```bash
# 获取会议受邀者列表
tmeet meeting invitees-list --meeting-id "100000000"

# 分页获取（翻下一页）
tmeet meeting invitees-list \
  --meeting-id "100000000" \
  --page-token "<next_page_token>" \
  --page-size 30
```

## 参数

| 参数 | 必填 | 默认值 | 说明 |
|------|------|--------|------|
| `--meeting-id <id>` | ✅ | — | 会议 ID |
| `--page-token <token>` | 否 | — | 分页游标，首页不传；后续翻页传入上一次响应的 `next_page_token` |
| `--page-size <n>` | 否 | `30` | 每页数量，默认 30，最大 30 |
| `--pos <n>` | 否 | — | ⚠️ **已弃用**：分页起始位置，请改用 `--page-token` |

## 常见错误

| 现象 | 处理 |
|------|------|
| `1000009042 无权限操作` | 操作者非会议创建者，仅创建者可调用，不重试 |
| `1000190004 meeting_id必须是整型` | meeting-id 参数非法，检查是否为纯数字会议 ID |
| `1000190457 会议不存在, 请核对meetingId` | meeting-id 没有对应会议，检查 ID 是否正确 |
