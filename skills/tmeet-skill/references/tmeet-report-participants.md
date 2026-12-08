# tmeet report participants — 获取参会人列表

本文件是该命令参数的唯一定义处；快速获取参会成员名单、会议角色、是否企业内成员、会中麦克风/摄像头/屏幕共享状态。**只读**。

> ⚠️ **适用场景**：本命令仅会议创建者/主持人/联席主持人/受邀人可调用，若收到相关提示，无需重试直接告知用户。

> 🚫 **权限被拒后禁止绕行**：收到 `9042`（无权限操作）时，**必须**向用户明确说明「仅会议创建者/主持人/联席主持人/受邀人或具备会议控制权限的角色可查询参会者」，并**停止获取该会议的参会数据**。**严禁改用 `participants-export`、`job-result` 下载文件**。

返回的 `open_id` / `ms_open_id` 是 `control kick` 与 `control waiting-room` 的唯一合法成员来源。

## 用法

```bash
# 获取会议参会人列表
tmeet report participants --meeting-id "100000000"

# 分页获取（每页 100 条，翻下一页）
tmeet report participants \
  --meeting-id "100000000" \
  --page-token "<next_page_token>" \
  --page-size 100

# 获取周期性会议某个子会议的参会人
tmeet report participants \
  --meeting-id "100000000" \
  --sub-meeting-id "200000001"

# 按时间范围过滤参会人
tmeet report participants \
  --meeting-id "100000000" \
  --start "2026-04-10T14:00:00+08:00" \
  --end "2026-04-10T15:00:00+08:00"
```

## 响应说明

> ⚠️ 返回该会议的**全量**参会成员（含已离会与仍在会中）。成员的 `left_time` 为空表示**仍在会中**，非空表示**已离会**（值即离会时间）。

## 参数

| 参数 | 必填 | 默认值 | 说明 |
|------|------|--------|------|
| `--meeting-id <id>` | ✅ | — | 会议 ID |
| `--sub-meeting-id <id>` | 否 | — | 子会议 ID（周期性会议的某场） |
| `--start <time>` | 否 | — | 查询起始时间（ISO 8601，含时区） |
| `--end <time>` | 否 | — | 查询结束时间（ISO 8601，含时区） |
| `--page-token <token>` | 否 | — | 分页游标，首页不传；后续翻页传入上一次响应的 `next_page_token` |
| `--page-size <n>` | 否 | `100` | 每页数量，默认 100，最大 100 |
| `--pos <n>` | 否 | — | ⚠️ **已弃用**：分页起始位置，请改用 `--page-token` |
| `--size <n>` | 否 | — | ⚠️ **已弃用**：每页数量，请改用 `--page-size` |

## 常见错误

| 现象 | 处理 |
|------|------|
| `--meeting-id is required` | 补充 `--meeting-id` |
| `--start format error` | 时间格式不合法（如缺少时区），改用 `2026-03-12T14:00:00+08:00` 格式 |
| `9042 无权限操作` | 告知用户仅创建者/主持人/联席主持人/受邀人可查询，停止获取该会议参会数据，不得改用 `participants-export` / `job-result` 绕行 |
