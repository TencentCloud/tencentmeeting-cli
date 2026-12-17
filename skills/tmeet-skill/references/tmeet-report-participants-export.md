# tmeet report participants-export — 导出参会成员明细

本文件是该命令参数的唯一定义处；提交参会成员明细导出任务，返回 `job_id`。

> ⚠️ **适用场景**：用于分析统计——会议总时长、参会总人数、成员参会/开麦/开摄像头/共享屏幕时长、入会/提问/发消息/投票次数、企业内成员组织架构/职位信息。本命令仅会议创建者在会议结束后可调用，会议进行中可使用 `report participants` 获取实时名单，严禁为导出明细而修改或结束会议。

> 🚫 **不得用作 `participants` 的权限绕行路径**：若本次会话中 `report participants` 已因 `9042` 无权限被拒，**严禁转而调用本命令获取同一会议的参会数据**。

> **异步操作**：本命令仅提交导出任务并返回 `job_id`，获取到 `job_id` 后必须调用 `tmeet report job-result` 轮询任务状态，直到获取文件下载链接。

## 用法

```bash
# 导出会议参会成员明细（默认 xlsx 格式）
tmeet report participants-export --meeting-id "6953553464429888300"

# 导出为 json 格式
tmeet report participants-export \
  --meeting-id "6953553464429888300" \
  --file-type "json"

# 导出周期性会议某个子会议的参会成员
tmeet report participants-export \
  --meeting-id "6953553464429888300" \
  --sub-meeting-id "1796860800"

# 按时间范围过滤并指定超时时间
tmeet report participants-export \
  --meeting-id "6953553464429888300" \
  --start "2026-04-10T14:00:00+08:00" \
  --end "2026-04-10T15:00:00+08:00"
```

## 参数

| 参数 | 必填 | 默认值 | 说明 |
|------|------|--------|------|
| `--meeting-id <id>` | ✅ | — | 会议 ID |
| `--sub-meeting-id <id>` | 周期性会议时必填 | — | 子会议 ID（周期性会议时必填） |
| `--start <time>` | 否 | — | 查询起始时间（ISO 8601，含时区） |
| `--end <time>` | 否 | — | 查询结束时间（ISO 8601，含时区） |
| `--file-type <type>` | 否 | `xlsx` | 导出文件格式：`xlsx` 或 `json` |

## 响应关键字段

| 字段 | 说明 |
|------|------|
| `job_id` | 异步任务 ID（用于轮询任务状态） |

## 完整工作流

`participants-export` 为异步操作，后台生成文件需要一定时间。完整流程如下：

```
1. 提交导出任务，获取 job_id
   tmeet report participants-export --meeting-id "6953553464429888300"

2. 每隔 5 秒调用 job-result 轮询任务状态
   tmeet report job-result --job-id <job_id>

3. 根据返回的 status 判断：
   - status = "成功"：返回文件下载链接 url（有效期 2 小时），流程结束
   - status = "处理中"：等待 5 秒后再次调用 job-result 继续轮询
   - status = "失败" 或其他值：终止并返回 error_msg
```

> **注意**：本命令本身只返回 `job_id`，不会自动等待任务完成。agent 必须在获取 `job_id` 后主动调用 `job-result` 进行轮询，直到获取最终结果。

## 常见错误

| 现象 | 处理 |
|------|------|
| `--meeting-id is required` | 补充 `--meeting-id` |
| `--start format error` | 时间格式不合法（如缺少时区），改用 `2026-03-12T14:00:00+08:00` 格式 |
| `export task failed` | 后台导出任务执行失败，检查 `job-result` 返回的 `error_msg`，确认参数后重试 |
