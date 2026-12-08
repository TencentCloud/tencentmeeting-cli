# tmeet meeting create — 创建会议

本文件是该命令参数的唯一定义处；创建普通会议或周期性会议。**写操作**，按 SKILL.md「写操作确认」执行。

- [用法](#用法)
- [参数](#参数)
- [常见错误](#常见错误)


> ℹ️ **附件失败语义**：任一附件上传失败 → 整单回滚，会议**不创建**；按返回错误信息修正后重试。

## 用法

```bash
# 创建普通会议（必填：主题、开始时间、结束时间）
tmeet meeting create \
  --subject "项目周会" \
  --start "2026-04-10T14:00:00+08:00" \
  --end "2026-04-10T15:00:00+08:00"

# 创建带密码的会议
tmeet meeting create \
  --subject "季度复盘" \
  --start "2026-04-10T14:00:00+08:00" \
  --end "2026-04-10T16:00:00+08:00" \
  --password "123456"

# 创建仅受邀成员可入会的会议，并开启等候室
tmeet meeting create \
  --subject "保密会议" \
  --start "2026-04-10T10:00:00+08:00" \
  --end "2026-04-10T11:00:00+08:00" \
  --join-type 2 \
  --waiting-room

# 创建每周周期性会议（按次数结束，共 10 次）
tmeet meeting create \
  --subject "每周站会" \
  --start "2026-04-10T09:30:00+08:00" \
  --end "2026-04-10T10:00:00+08:00" \
  --meeting-type 1 \
  --recurring-type 2 \
  --until-type 1 \
  --until-count 10

# 创建每天周期性会议（按日期结束）
tmeet meeting create \
  --subject "每日站会" \
  --start "2026-04-10T09:00:00+08:00" \
  --end "2026-04-10T09:30:00+08:00" \
  --meeting-type 1 \
  --recurring-type 0 \
  --until-type 0 \
  --until-date "2026-05-10T00:00:00+08:00"

# 创建会议并邀请成员（最多 100 人，openid 列表）
tmeet meeting create \
  --subject "需求评审" \
  --start "2026-04-10T14:00:00+08:00" \
  --end "2026-04-10T15:00:00+08:00" \
  --invitees "open_id1,open_id2,open_id3"

# 显式关闭音频水印 / 自动文字逐字稿（注意必须使用 = 形式传 false）
tmeet meeting create \
  --subject "无水印会议" \
  --start "2026-04-10T14:00:00+08:00" \
  --end "2026-04-10T15:00:00+08:00" \
  --audio-watermark=false \
  --auto-asr=false

# 允许参会成员会后查看参会期间的逐字稿
tmeet meeting create \
  --subject "项目复盘" \
  --start "2026-04-10T14:00:00+08:00" \
  --end "2026-04-10T15:00:00+08:00" \
  --allow-after-meeting-view

# 创建会议并附带描述文本与本地附件（多个附件必须重复 --attachment；文件名允许包含英文逗号）
tmeet meeting create \
  --subject "方案评审" \
  --start "2026-04-10T14:00:00+08:00" \
  --end "2026-04-10T15:00:00+08:00" \
  --description "评审材料见附件" \
  --attachment "./方案.pdf" \
  --attachment "./数据,终版.xlsx"
```

## 参数

| 参数 | 必填 | 默认值 | 说明                                               |
|------|------|--------|--------------------------------------------------|
| `--subject <text>` | ✅ | — | 会议主题                                             |
| `--start <time>` | ✅ | — | 开始时间（ISO 8601，含时区）                               |
| `--end <time>` | ✅ | — | 结束时间（ISO 8601，含时区）                               |
| `--password <pwd>` | 否 | — | 会议密码（4~6 位数字）                                    |
| `--timezone <tz>` | 否 | — | 时区，如 `Asia/Shanghai`                             |
| `--meeting-type <n>` | 否 | `0` | 会议类型：`0`-普通，`1`-周期性                              |
| `--join-type <n>` | 否 | `0` | 入会限制：`1`-所有成员，`2`-仅受邀，`3`-仅企业内部                  |
| `--waiting-room` | 否 | `false` | 开启等候室                                            |
| `--recurring-type <n>` | 周期性时使用 | `0` | 重复类型：`0`-每天，`1`-每周一至五，`2`-每周，`3`-每两周，`4`-每月      |
| `--until-type <n>` | 周期性时使用 | `0` | 结束类型：`0`-按日期，`1`-按次数                             |
| `--until-count <n>` | 周期性时使用 | `7` | 重复次数（每天/每个工作日/每周最大 500，每两周/每月最大 50）              |
| `--until-date <date>` | 周期性按日期结束时使用 | — | 结束日期（ISO 8601，含时区，如 `2026-05-10T00:00:00+08:00`） |
| `--invitees <ids>` | 否 | — | 邀请成员的 openid 列表，逗号分隔或重复传参，最多 100 人              |
| `--water-mark-type <n>` | 否 | `2` | 文字水印：`0`-单排，`1`-双排，`2`-关闭<br>● 个人账号：默认为2<br>● 企业/组织账号：<br>  ✧ 企业设置强制态-使用企业设置作为强制态，入参不生效<br>  ✧ 企业未设置强制态-使用企业设置作为默认值，入参覆盖默认值 |
| `--audio-watermark` | 否 | `false` | 音频水印： ✧ 企业设置强制态-使用企业设置作为强制态，入参不生效<br>  ✧ 企业未设置强制态-使用企业设置作为默认值，入参覆盖默认值<br>显式关闭需使用 `--audio-watermark=false` |
| `--auto-record-type <type>` | 否 | `none` | 主持人入会后自动录制会议：`none`-关，`cloud`-云录制<br>● 个人账号：默认none<br>● 企业/组织账号：<br>  ✧ 企业设置强制态-使用企业设置作为强制态，入参不生效<br>  ✧ 企业未设置强制态-使用企业设置作为默认值，入参覆盖默认值 |
| `--auto-asr` | 否 | `false` | 自动文字逐字稿： ✧ 企业设置强制态-使用企业设置作为强制态，入参不生效<br>  ✧ 企业未设置强制态-使用企业设置作为默认值，入参覆盖默认值<br>显式关闭需使用 `--auto-asr=false` |
| `--allow-after-meeting-view` | 否 | `false` | 允许参会人会后查看逐字稿：`true`-允许，`false`-不允许。默认 `false`，不传则不向 API 传递该参数；显式关闭需使用 `--allow-after-meeting-view=false` |
| `--description <text>` | 否 | — | 会议描述文本                                           |
| `--attachment <path>` | 否 | — | 本地附件路径；**多个附件必须重复 `--attachment`，不支持在单个值里用英文逗号串联**（文件名中的英文逗号会被完整保留） |

## 常见错误

| 现象 | 处理 |
|------|------|
| `--subject is required` | 缺少必填参数，补充 `--subject` |
| `--start format error` | 时间格式不合法（如缺少时区），改用 `2026-03-12T14:00:00+08:00` 格式 |
