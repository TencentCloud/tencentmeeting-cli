# tmeet meeting update — 更新会议

本文件是该命令参数的唯一定义处；更新会议主题、时间、入会限制、周期规则、受邀人与附件。**写操作**，必须先向用户列出将变更的字段及前后值并取得确认。

- [用法](#用法)
- [参数](#参数)
- [常见错误](#常见错误)


> ⚠️ **`--meeting-type 1` 的使用条件**：仅当需要修改**周期规则**（`--recurring-type` / `--until-type` / `--until-count` / `--until-date`）或修改**某场子会议**（`--sub-meeting-id`）时，必须传 `--meeting-type 1`。**只修改主题、时间、密码、入会限制、水印、录制、邀请列表等与周期规则无关的字段时，不需要传 `--meeting-type`**，服务端不会因此把周期性会议改成普通会议，周期规则不会丢失。

> ⚠️ **邀请变更**：`--invitees` 与 `--invitees-type` 必须同时使用。`--invitees` 单次最多 100 人。

> ⚠️ **附件变更（不可逆）**：`--attachment-clear` / `--attachment-remove` 会删除会议附件，**不可恢复**；执行前须向用户列出将移除/清空的 `file_id` 与原文件名并取得明确确认。`--attachment-clear` 与 `--attachment-add` / `--attachment-remove` **互斥**，不得同传。`--description ""`（显式空串）= 清空原描述文本，与「不传 `--description`」语义不同。

> ⚠️ **多附件传法（易错）**：`--attachment-add` 只接受**单个本地路径**；需要上传多个文件时**必须重复该 flag**，**禁止**用英文逗号在一个值里串联（否则含逗号的文件名会被切成不存在的路径）。`--attachment-remove` 接收的是服务端下发的 `file_id`（不含逗号），可用英文逗号分隔或重复传参。

> ⚠️ **不能改「已结束」的会议**：`status=已结束` 的会议不能再 update。改期 / 改会前，若 `meeting search` / `list` 返回多个同名会议，先用返回里的 `status` 字段排除「已结束」。

> ℹ️ **附件失败语义**：任一附件上传失败 → 整单回滚，会议**不修改**；按返回错误信息修正后重试。

## 用法

```bash
# 修改会议主题
tmeet meeting update --meeting-id "6953553464429888300" --subject "新主题"

# 修改时间
tmeet meeting update \
  --meeting-id "6953553464429888300" \
  --start "2026-04-10T15:00:00+08:00" \
  --end "2026-04-10T16:00:00+08:00"

# 修改入会限制并开启等候室
tmeet meeting update \
  --meeting-id "6953553464429888300" \
  --join-type 3 \
  --waiting-room

# 修改周期规则（必须传 --meeting-type 1）
tmeet meeting update \
  --meeting-id "6953553464429888300" \
  --meeting-type 1 \
  --subject "每周站会（新主题）" \
  --recurring-type 2 \
  --until-type 1 \
  --until-count 20

# 只修改周期性会议中的某一场子会议时间（不修改周期规则）
tmeet meeting update \
  --meeting-id "6953553464429888300" \
  --meeting-type 1 \
  --sub-meeting-id "6953553464429888301" \
  --start "2026-04-17T10:00:00+08:00" \
  --end "2026-04-17T11:00:00+08:00"

# 在原邀请列表上追加成员
tmeet meeting update \
  --meeting-id "6953553464429888300" \
  --invitees "open_id4,open_id5" \
  --invitees-type add

# 从原邀请列表移除指定成员
tmeet meeting update \
  --meeting-id "6953553464429888300" \
  --invitees "open_id1" \
  --invitees-type remove

# 整体覆盖邀请列表
tmeet meeting update \
  --meeting-id "6953553464429888300" \
  --invitees "open_id1,open_id2,open_id3" \
  --invitees-type replace

# 显式关闭音频水印 / 自动文字逐字稿（注意必须使用 = 形式传 false）
tmeet meeting update \
  --meeting-id "6953553464429888300" \
  --audio-watermark=false \
  --auto-asr=false

# 允许参会成员会后查看参会期间的逐字稿
tmeet meeting update \
  --meeting-id "6953553464429888300" \
  --allow-after-meeting-view

# 替换会议描述文本
tmeet meeting update \
  --meeting-id "6953553464429888300" \
  --description "新的会议描述"

# 清空描述文本（显式空串，与「不传」语义不同）
tmeet meeting update \
  --meeting-id "6953553464429888300" \
  --description ""

# 追加本地附件（在现有附件之上合并）
tmeet meeting update \
  --meeting-id "6953553464429888300" \
  --attachment-add "./补充材料.pdf"

# 按 file_id 移除指定附件（需先 meeting get 查到 description.attachments[].file_id）
tmeet meeting update \
  --meeting-id "6953553464429888300" \
  --attachment-remove "fid_xxx,fid_yyy"

# 清空全部附件（与 --attachment-add / --attachment-remove 互斥）
tmeet meeting update \
  --meeting-id "6953553464429888300" \
  --attachment-clear
```

## 参数

| 参数 | 必填 | 默认值 | 说明                                               |
|------|------|--------|--------------------------------------------------|
| `--meeting-id <id>` | ✅ | — | 会议 ID                                            |
| `--subject <text>` | 否 | — | 新会议主题                                            |
| `--start <time>` | 否 | — | 新开始时间（ISO 8601，含时区）                              |
| `--end <time>` | 否 | — | 新结束时间（ISO 8601，含时区）                              |
| `--password <pwd>` | 否 | — | 新会议密码（4~6 位数字）                                   |
| `--timezone <tz>` | 否 | — | 新时区                                              |
| `--meeting-type <n>` | 修改周期规则或子会议时必填 | `0` | 会议类型：`0`-普通，`1`-周期性；仅修改主题/时间等非周期字段时不需要传 |
| `--join-type <n>` | 否 | `0` | 入会限制：`1`-所有成员，`2`-仅受邀，`3`-仅企业内部                  |
| `--waiting-room` | 否 | `false` | 开启等候室                                            |
| `--recurring-type <n>` | 周期性时使用 | `0` | 重复类型：`0`-每天，`1`-每周一至五，`2`-每周，`3`-每两周，`4`-每月      |
| `--until-type <n>` | 周期性时使用 | `0` | 结束类型：`0`-按日期，`1`-按次数                             |
| `--until-count <n>` | 周期性时使用 | `7` | 重复次数（每天/每个工作日/每周最大 500，每两周/每月最大 50）              |
| `--until-date <date>` | 周期性按日期结束时使用 | — | 结束日期（ISO 8601，含时区，如 `2026-05-10T00:00:00+08:00`） |
| `--sub-meeting-id <id>` | 修改单场子会议时使用 | — | 子会议 ID：仅修改该场子会议的时间；**不可与 `--recurring-type` / `--until-type` / `--until-count` / `--until-date` 同时使用**。不填则修改整个周期性会议 |
| `--invitees <ids>` | 与 `--invitees-type` 同时使用 | — | 待变更的邀请成员 openid 列表，逗号分隔或重复传参                |
| `--invitees-type <s>` | 同上 | — | 邀请变更策略：`add` / `remove` / `replace`                |
| `--water-mark-type <n>` | 否 | `2` | 文字水印：`0`-单排，`1`-双排，`2`-关闭<br>● 个人账号：默认为2<br>● 企业/组织账号：<br>  ✧ 企业设置强制态-使用企业设置作为强制态，入参不生效<br>  ✧ 企业未设置强制态-使用企业设置作为默认值，入参覆盖默认值 |
| `--audio-watermark` | 否 | `false` | 音频水印： ✧ 企业设置强制态-使用企业设置作为强制态，入参不生效<br>  ✧ 企业未设置强制态-使用企业设置作为默认值，入参覆盖默认值<br>显式关闭需使用 `--audio-watermark=false` |
| `--auto-record-type <type>` | 否 | `none` | 主持人入会后自动录制会议：`none`-关，`cloud`-云录制<br>● 个人账号：默认none<br>● 企业/组织账号：<br>  ✧ 企业设置强制态-使用企业设置作为强制态，入参不生效<br>  ✧ 企业未设置强制态-使用企业设置作为默认值，入参覆盖默认值 |
| `--auto-asr` | 否 | `false` | 自动文字逐字稿： ✧ 企业设置强制态-使用企业设置作为强制态，入参不生效<br>  ✧ 企业未设置强制态-使用企业设置作为默认值，入参覆盖默认值<br>显式关闭需使用 `--auto-asr=false` |
| `--allow-after-meeting-view` | 否 | — | 允许参会人会后查看逐字稿：`true`-允许，`false`-不允许。默认 `false`，不传则不向 API 传递该参数；显式关闭需使用 `--allow-after-meeting-view=false` |
| `--description <text>` | 否 | — | 会议描述文本；传入 `""`（空串）= 清空原描述，**与「不传」语义不同** |
| `--attachment-add <path>` | 否 | — | 追加本地附件；**多个附件必须重复 `--attachment-add`，不支持在单个值里用英文逗号串联**（文件名中的英文逗号会被完整保留） |
| `--attachment-remove <ids>` | 否 | — | 按 `file_id` 移除附件，可重复传参或英文逗号分隔；需先 `meeting get` 查 `file_id` |
| `--attachment-clear` | 否 | `false` | 清空全部附件；与 `--attachment-add` / `--attachment-remove` **互斥** |

## 常见错误

| 现象 | 处理 |
|------|------|
| `--start format error` | 时间格式不合法（如缺少时区），改用 `2026-03-12T14:00:00+08:00` 格式 |
