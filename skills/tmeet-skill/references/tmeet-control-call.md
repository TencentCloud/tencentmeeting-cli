# tmeet control call — 呼叫成员入会

本文件是该命令参数的唯一定义处；会中向指定成员发起入会呼叫，邀请其加入当前正在进行的会议。

> ⚠️ **高风险写操作，执行前请确认用户意图。被呼叫成员的腾讯会议客户端会收到入会呼叫通知。**

> ⚠️ **适用场景**：成员通过用户 `open_id` 指定，可通过 `tmeet contact search` 查询获得。本命令仅会议创建者/主持人/联席主持人在会议进行中可调用，若收到相关提示，无需重试直接告知用户。

## 用法

```bash
# 通过英文逗号分隔传入多个 open_id
tmeet control call \
  --meeting-id "6953553464429888300" \
  --users "open_id1,open_id2"

# 重复传入 --users 参数
tmeet control call \
  --meeting-id "6953553464429888300" \
  --users "open_id1" \
  --users "open_id2"
```

## 参数

| 参数 | 必填 | 默认值 | 说明 |
|------|------|--------|------|
| `--meeting-id <id>` | ✅ | — | 会议 ID |
| `--users <list>` | ✅ | — | 待呼叫成员 `open_id` 列表，支持英文逗号分隔或重复传入该参数，最多 20 个 |

## 常见错误

| 现象 | 处理 |
|------|------|
| `--meeting-id is required` | 补充 `--meeting-id` |
| `--users/--sip-users/--pstn-users, at least one of them is required` | 至少传入 `--users` |
| `9042 没有权限` / `9042 无权限进行该操作` | 操作者需为创建者/主持人/联席主持人；确认身份与权限后告知用户，不重试 |
