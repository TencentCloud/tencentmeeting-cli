# tmeet record share-set — 修改分享、授权成员与查看权限

本文件是该命令参数的唯一定义处；修改录制分享配置、授权成员，或设置参会人和受邀人查看权限。**写操作**：展示目标、具体变更及影响，取得真实确认后执行，不把一般读取需求当作写授权。

`--action` 选择两个**互相独立**的操作，专属参数不可混用；省略时默认 `sharing`。

- [sharing 分享模式](#sharing分享模式)
- [参数](#参数)
- [用法](#用法)
- [响应结构](#响应结构)
- [常见错误](#常见错误)

| --action | 用途 | 底层接口 |
|------|------|------|
| `sharing`（默认） | 改分享配置、批量增删授权成员；至少提供一项变更；一次可组合配置修改、加成员、删成员 | SetRecordPermissionConfigMcp / BatchAddGrantUsers / BatchRemoveGrantUsers |
| `participant-permission` | 设置参会人和受邀人查看权限；**仅录制创建者可设置**（后端校验） | SetParticipantPermissionMcp |

## sharing：分享模式

| permission-point-id | 含义 | 需要 pwd |
|------|------|------|
| 1 | 所有人可查看 | 否 |
| 2 | 所有人需密码查看 | 是 |
| 3 | 所有人需申请权限 | 否 |
| 4 | 同企业可查看 | 否 |
| 5 | 同企业需密码查看 | 是 |
| 6 | 同企业需申请权限 | 否 |

## 参数

### sharing

| 参数 | 必填 | 说明 |
|------|------|------|
| `--action sharing` | 否 | 省略即默认；两个操作只能选一个，不能重复传 `--action` |
| `--meeting-record-id <id>` | ✅ | 目标录制 ID |
| `--switch-state` | 否 | 分享总开关；关闭显式传 `--switch-state=false`；与 permission-point-id 互斥 |
| `--permission-point-id <n>` | 否 | 分享模式 1～6；模式 2/5 必须提供 pwd |
| `--pwd <pwd>` | 按模式 | 4～10 位字母或数字密码；不沿用旧 password 参数 |
| `--expired-time-type <n>` | 否 | `0`-永久、`1`-7天、`2`-15天、`3`-30天、`4`-自定义；填枚举而非天数 |
| `--expired-time <time>` | 按类型 | ISO 8601，自定义类型 4 时必填；仅类型 4 生效 |
| `--download-enable` | 否 | 是否允许观看者下载；企业锁定下载时后端可能忽略，以实际结果为准 |
| `--view-minutes-enable` | 否 | 是否允许观看者查看逐字稿与纪要 |
| `--rooms-enable` | 否 | 是否允许 Rooms 会议室设备查看 |
| `--add-members <openid:perm>` | 否 | 可重复；perm 为 `0`-查看、`1`-管理，省略默认 0 |
| `--remove-members <openid>` | 否 | 可重复，填真实 OpenId |

### participant-permission

| 参数 | 必填 | 说明 |
|------|------|------|
| `--action participant-permission` | ✅ | 选择该独立操作 |
| `--meeting-record-id <id>` | ✅ | 目标录制 ID，**纯数字** `uni_record_id` |
| `--participant-perm <n>` | ✅ | 档位 1～5，见下表；只传一个值 |

| participant-perm | 含义 |
|------|------|
| 1 | 可查看参会期间的逐字稿 |
| 2 | 可查看整场会议的逐字稿和纪要 |
| 3 | 需指定分享或者链接分享 |
| 4 | 可查看全部录制内容 |
| 5 | 可查看整场会议的纪要 |

两个 action 的专属参数互斥：`participant-permission` 带任何 sharing 参数，或 `sharing` 带 `--participant-perm`，都会报 `--<flag> is not supported by --action <action>`；按目标删掉对方参数，不换 action 试探。仅创建者可设置该权限，非创建者被后端拒绝时说明限制，不反复重试。

## 用法

```bash
# 以下写示例只在具体变更已确认后执行
# 所有人凭密码查看（省略 --action 即默认 sharing）
tmeet record share-set --meeting-record-id "record_abc123" --permission-point-id 2 --pwd "ab1234"

# 关闭分享；不同时传分享模式
tmeet record share-set --meeting-record-id "record_abc123" --switch-state=false

# 链接 30 天有效，枚举是 3
tmeet record share-set --meeting-record-id "record_abc123" --expired-time-type 3

# 自定义有效期
tmeet record share-set --meeting-record-id "record_abc123" --expired-time-type 4 --expired-time "2026-12-31T23:59+08:00"

# 同企业查看，并变更已确认的成员
tmeet record share-set --meeting-record-id "record_abc123" --permission-point-id 4 --add-members "openid_a:0" --remove-members "openid_b"

# participant-permission：参会人和受邀人可查看整场会议录制（仅创建者）
tmeet record share-set --action participant-permission --meeting-record-id "1234567890" --participant-perm 4

# participant-permission：不额外授权
tmeet record share-set --action participant-permission --meeting-record-id "1234567890" --participant-perm 3
```

只传用户要改的项目；布尔关闭显式传 false，不把省略解释成关闭。成员优先使用已知 OpenId；需要按姓名完成授权动作时，可按 SKILL.md「成员身份解析」解析（见 `tmeet contact search`），不能用 ms_open_id 替代或用于通用查人。

## 响应结构

`sharing` 的响应 data 为 JSON 字符串，解析这一层后读取以下字段；若实际类型不同，保留原输出并记录差异，不强制重复解析。`participant-permission` 直接透传该接口响应，没有 results[] 聚合结构。

| 字段 | 说明 |
|------|------|
| results[] | 仅 `sharing`；各项包含 op（settings/add/remove）、ok、message、trace_id、原始 data，失败时含 error |
| succeeded / failed | 仅 `sharing`；成功/失败子操作数 |

`sharing` 整体非零退出不代表全部失败。逐项报告结果，不整批重跑；超时或结果未知时先核对状态，不盲目重复写入。需要重试时只针对确认范围内、已核实失败的操作。

## 常见错误

| 现象 | 处理 |
|------|------|
| share-set 部分成功或写结果未知 | 检查各项/当前状态，不整批重跑或重复提交 |
| share-set 两个 action 的专属参数混传 | 按 `--<flag> is not supported by --action <action>` 定位并删掉另一操作的参数，不猜值、不换 action 试探 |
| participant-permission 缺 `--participant-perm` 或值不在 1～5 | 按用户目标选定 1～5 中的一个档位，不填 0、不沿用旧分享参数 |
| participant-permission 报非创建者无权限 | 说明仅录制创建者可设置，请创建者操作，不反复重试 |
| 分享参数不识别 | 核对配套版本帮助；不回退到旧 enable-sharing/password 等参数碰运气 |
