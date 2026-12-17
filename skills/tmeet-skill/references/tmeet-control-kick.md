# tmeet control kick — 踢出会议成员

本文件是该命令参数的唯一定义处；将指定成员从当前正在进行的会议中移除。

> ⚠️ **高风险写操作：被踢出的成员会立即离开会议。默认允许被踢成员重新入会（`--allow-rejoin` 默认 `true`）；如需不允许重新入会，可显式传 `--allow-rejoin=false`。执行前必须向用户明确列出将被踢出的成员。**

> ⚠️ **适用场景**：本命令仅会议创建者/主持人/联席主持人在会议进行中可调用，若收到相关提示，无需重试直接告知用户。

> 🔒 **成员来源约束：`kick` 的目标必须是当前会议中的实际参会人，其 `open_id` / `ms_open_id` 必须从 `tmeet report participants` 的返回结果中获取，严禁使用 `tmeet contact search` 通讯录查询的结果作为来源。**

> 原因：通讯录查询返回的是组织成员名录，并不代表他们已加入当前会议；而踢人操作仅对会中成员有效，且需要区分普通成员、Sip、Pstn 三类设备身份，这些信息只有 `report participants` 才能准确提供。

支持踢出三类对象（身份类型以 `report participants` 返回的字段为准）：
- **普通成员**：通过 `--users` 传入参会人 `open_id`（不包含 Sip/Pstn 设备）
- **Sip 设备**：通过 `--sip-users` 传入设备 `ms_open_id`
- **Pstn 设备**：通过 `--pstn-users` 传入设备 `ms_open_id`

## 用法

```bash
# 踢出普通成员（默认允许重新入会）
tmeet control kick \
  --meeting-id "6953553464429888300" \
  --users "open_id1,open_id2"

# 重复传入 --users 参数
tmeet control kick \
  --meeting-id "6953553464429888300" \
  --users "open_id1" \
  --users "open_id2"

# 同时踢出普通成员、Sip 设备、Pstn 设备
tmeet control kick \
  --meeting-id "6953553464429888300" \
  --users "open_id1" \
  --sip-users "ms_open_id_sip1" \
  --pstn-users "ms_open_id_pstn1"

# 不允许被踢成员重新入会
tmeet control kick \
  --meeting-id "6953553464429888300" \
  --allow-rejoin=false \
  --users "open_id1,open_id2"
```

## 参数

| 参数 | 必填 | 默认值 | 说明 |
|------|------|--------|------|
| `--meeting-id <id>` | ✅ | — | 会议 ID |
| `--users <list>` | 三选一 | — | 待踢出的普通成员 `open_id` 列表（不含 Sip/Pstn 设备），支持英文逗号分隔或重复传入该参数 |
| `--sip-users <list>` | 三选一 | — | 待踢出的 Sip 设备 `ms_open_id` 列表，支持英文逗号分隔或重复传入该参数 |
| `--pstn-users <list>` | 三选一 | — | 待踢出的 Pstn 设备 `ms_open_id` 列表，支持英文逗号分隔或重复传入该参数 |
| `--allow-rejoin` | 否 | `true` | 被踢出的成员是否允许重新加入会议；不传则默认 `true`（允许重新入会），传 `--allow-rejoin=false` 不允许重新入会 |

> `--users` / `--sip-users` / `--pstn-users` **至少必填一种**，且**三者总数合计最多 20 个**。

## 常见错误

| 现象 | 处理 |
|------|------|
| `--meeting-id is required` | 补充 `--meeting-id` |
| `--users/--sip-users/--pstn-users, at least one of them is required` | 至少传入其中一个 |
| `the total number of --users/--sip-users/--pstn-users is too long, max is 20` | 减少数量，使三者合计不超过 20 |
| `9042 没有权限` / `9042 无权限进行该操作` | 操作者需为创建者/主持人/联席主持人；确认身份与权限后告知用户，不重试 |
