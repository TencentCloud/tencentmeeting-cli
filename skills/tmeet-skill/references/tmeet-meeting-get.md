# tmeet meeting get — 获取会议详情

本文件是该命令参数的唯一定义处；按会议号或会议 ID 取单场会议详情及关联录制的权限状态。

## 用法

```bash
# 通过会议 ID 查询（优先级更高）
tmeet meeting get --meeting-id "6953553464429888300"

# 通过会议码查询
tmeet meeting get --meeting-code "123456789"

# 通过会议链接（短链接）查询
tmeet meeting get --meeting-link "https://meeting.tencent.com/dm/xxxxxxxx"

# 周期性会议：定位到其中某一场子会议，仅返回该场时间范围内的录制与元宝纪要
tmeet meeting get --meeting-id "6953553464429888300" --sub-meeting-id "6953553464429888301"
```

## 参数

| 参数 | 必填 | 说明 |
|------|------|------|
| `--meeting-id <id>` | 三选一 | 会议 ID（三者中优先级最高） |
| `--meeting-code <code>` | 三选一 | 会议码 |
| `--meeting-link <link>` | 三选一 | 会议链接（短链接）；**不可与 `--sub-meeting-id` 同时使用** |
| `--sub-meeting-id <id>` | 否 | 周期性会议子会议 ID；传入后 `records[]` 与元宝纪要只保留该子会议时间范围内的条目。**若该 ID 在本会议中不存在，自动降级为整场查询**（不带子会议过滤），响应 `hints` 中会给出中文提示 |

> `--meeting-id`、`--meeting-code`、`--meeting-link` 必须提供其中一个，优先级为 `--meeting-id` > `--meeting-code` > `--meeting-link`。

> **何时用 `--sub-meeting-id`**：用户问「某一场 / 这周那场 / 上周那场」+ 周期会，或需要把某场子会议的录制/纪要单独展示时，优先在 `meeting get` 直接传 `--sub-meeting-id`，而不是先不带它拿到整场结果再在前端二次过滤。

## 响应关键字段

响应 `data.meeting_info_list[]` 中每条会议含录制相关字段：

| 字段路径 | 说明 |
|---------|------|
| `records[]` | 录制列表（⚠️ 仅返回最近若干条，见下方分页限制） |
| `records[].permission_status` | 权限状态（取值见下方决策规则） |
| `records[].state` | 录制状态（如 `转码完成，可根据录制文件权限进行下一步`；录制/转码过程中会有相应中间状态） |
| `records[].meeting_record_id` | 会议录制 ID |
| `records[].record_file_id` | 录制文件 ID |
| `records[].subject` | 录制标题 |
| `records[].duration` | 录制时长 |
| `records[].url` | 录制播放地址 |
| `records[].type` | 录制类型（如 `云录制`） |
| `records[].media_start_time` | 录制开始时间 |
| `records[].record_file_count` | 录制文件数量 |
| `records_total_count` | 录制总数（可能远大于 `records[]` 实际返回条数） |
| `sub_meetings[]` | 子会议列表（仅周期性会议返回） |
| `sub_meetings[].sub_meeting_id` | 子会议 ID |
| `sub_meetings[].start_time` / `end_time` | 子会议起止时间 |
| `sub_meetings[].status` | 子会议状态 |
| `current_sub_meeting_id` | 当前/下一场子会议 ID（周期性会议） |
| `has_more_sub_meeting` | 是否还有更多子会议（0=已全部返回） |

> **注意**：`sub_meetings[]` 仅含 `sub_meeting_id` / `start_time` / `end_time` / `status` 四个基本字段，**不含 `records[]`**。周期性会议的录制统一在顶层 `records[]` 中返回；`records[]` 条目**不含 `sub_meeting_id`**，需按 `media_start_time` 与子会议的起止时间对齐归属到具体子会议。

> **⚠️ records 分页限制**：`meeting get` **不支持分页参数**（无 `--page-token`/`--page-size`）。当 `records_total_count` 大于实际返回条数时（`records[]` 仅返回最近若干条），**无法通过 `meeting get` 翻页获取全部录制**。如需完整录制列表，按时间范围 `meeting list-ended` 分批查询（含 `permission_status`）；`record search` 支持分页且是录制检索的统一入口，但只返回已有权限的录制、不含 `permission_status`，仅适用于查自己有权限的录制。

> **`permission_status` 决策规则**：
> - `can_view`：直接展示录制信息（标题、时长、播放地址），可继续获取纪要/逐字稿
> - `can_apply`：有录制但无查看权限。若该条已返回 `url`（录制链接），**先把链接给用户并说明「打开后仍需向创建者申请权限才能查看」，再询问是否现在申请**；没有链接时才直接进入申请。申请时先 `record permission-apply --action prepare` 展示申请预览并等待用户明确确认，再 `record permission-apply --action commit` 提交；录制中 / 转码中不得发起申请，申请前后用户确认不可省略。
> - `closed`：告知用户录制已被关闭，无法查看
> - `deleted`：告知用户录制已被删除，无法查看
> - `password_required`：告知用户需要密码，请用户提供密码后重试

> **`--compact` 不影响 `permission_status`**：启用 `--compact` 时 `records[]` 仍保留 `permission_status` 及全部字段，可放心使用。

## 常见错误

| 现象 | 处理 |
|------|------|
| `--meeting-id is required` | 缺少必填参数，补充 `--meeting-id` 或改用 `--meeting-code` / `--meeting-link` |
| 显式传了 `--meeting-code` 且报错表示会议号无效 / 会议不存在 | 会议号无效即停，格式见 SKILL.md「会议标识」；**不换值重试、不改用其他查询操作兜底** |
| 显式传了 `--meeting-link` 且报错表示链接无效 / 会议不存在 | 请用户确认链接是否为完整会议链接（形如 `https://meeting.tencent.com/dm/xxx`），**不要再尝试其他查询操作** |
