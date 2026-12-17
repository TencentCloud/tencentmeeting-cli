# tmeet control waiting-room — 等候室管理

本文件是该命令参数的唯一定义处；将等候室成员移入移出会议、将会中成员移出至等候室。

> ⚠️ **高风险写操作，执行前请确认用户意图。**

> ⚠️ **适用场景**：本命令仅会议创建者/主持人/联席主持人可调用（等候室成员移入/移出会议仅会议开始前、进行中可调用；会中成员移至等候室仅进行中可调用），若收到相关提示，无需重试直接告知用户。

> 🔒 **成员来源约束：操作的目标成员必须是当前会议等候室或会中的成员，其 `open_id` / `ms_open_id` 必须从 `tmeet report participants` 或 `tmeet report waiting-room-log` 的返回结果中获取，严禁使用 `tmeet contact search` 通讯录查询的结果作为来源。**

支持三种操作类型：

- **enter-meeting**：主持人将等候室成员移入会议
- **back-to-waiting**：主持人将会中成员移回等候室
- **expel**：主持人将等候室成员移出（踢出会议）

## 用法

```bash
# 将等候室成员移入会议
tmeet control waiting-room \
  --meeting-id "6953553464429888300" \
  --operate-type enter-meeting \
  --users "open_id1,open_id2"

# 将会中成员移回等候室
tmeet control waiting-room \
  --meeting-id "6953553464429888300" \
  --operate-type back-to-waiting \
  --users "open_id1,open_id2"

# 将等候室成员移出（踢出会议），不允许再次加入
tmeet control waiting-room \
  --meeting-id "6953553464429888300" \
  --operate-type expel \
  --users "open_id1,open_id2"

# 将等候室成员移出，允许再次加入会议
tmeet control waiting-room \
  --meeting-id "6953553464429888300" \
  --operate-type expel \
  --allow-rejoin \
  --users "open_id1,open_id2"

# 将等候室成员移出，显式不允许再次加入会议
# 注意：bool 类型显式设为 false 时必须使用等号语法 --allow-rejoin=false，不能写成 --allow-rejoin false
tmeet control waiting-room \
  --meeting-id "6953553464429888300" \
  --operate-type expel \
  --allow-rejoin=false \
  --users "open_id1,open_id2"

# 同时操作 sip 设备和 pstn 设备
tmeet control waiting-room \
  --meeting-id "6953553464429888300" \
  --operate-type expel \
  --sip-users "ms_open_id_sip1" \
  --pstn-users "ms_open_id_pstn1"
```

## 参数

| 参数 | 必填 | 默认值 | 说明 |
|------|------|--------|------|
| `--meeting-id <id>` | ✅ | — | 会议 ID |
| `--operate-type <type>` | ✅ | — | 操作类型：`enter-meeting`（主持人将等候室成员移入会议）、`back-to-waiting`（主持人将会中成员移入等候室）、`expel`（主持人将等候室成员移出） |
| `--users <list>` | 三选一 | — | 待操作的普通成员 `open_id` 列表（不含 Sip/Pstn 设备），支持英文逗号分隔或重复传入该参数 |
| `--sip-users <list>` | 三选一 | — | 待操作的 Sip 设备 `ms_open_id` 列表，支持英文逗号分隔或重复传入该参数 |
| `--pstn-users <list>` | 三选一 | — | 待操作的 Pstn 设备 `ms_open_id` 列表，支持英文逗号分隔或重复传入该参数 |
| `--allow-rejoin` | 否 | — | 移出后是否允许再次加入会议（仅 `--operate-type=expel` 时生效） |

> `--users` / `--sip-users` / `--pstn-users` **至少必填一种**，且**三者总数合计最多 20 个**。

## 常见错误

| 现象 | 处理 |
|------|------|
| `--meeting-id is required` | 补充 `--meeting-id` |
| `--operate-type is required` | 补充 `--operate-type` |
| `--users/--sip-users/--pstn-users, at least one of them is required` | 至少传入其中一个 |
| `the total number of --users/--sip-users/--pstn-users is too long, max is 20` | 减少数量，使三者合计不超过 20 |
| `9042 没有权限` / `9042 无权限进行该操作` | 操作者需为创建者/主持人/联席主持人；确认身份与权限后告知用户，不重试 |
| `15004 操作失败，会议人数已达上限` | `enter-meeting` 时常见，需先释放名额 |
| `190004 参数非法` | 检查参数格式与取值 |
