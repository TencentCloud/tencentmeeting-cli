# tmeet record content — 读录制内容

本文件是该命令参数的唯一定义处；按 action 读取纪要、待办、逐字稿、段落或时间轴。

每次必填一个 action：minutes、todos、transcript、paragraphs 或 timeline。目标为 record-file-id 与 share-url 二选一。

读取前先按 `record search`（或 `meeting get` / `list-ended`）返回的 `state` 与 `transcript_state` 判断是否可读：录制中/转码中、逐字稿生成中或未生成时不调用，也不重试。

批量读取：search 命中超过 5 场、需逐场取逐字稿/纪要时，先告知场次数与耗时、建议分批并询问要全文还是要点，经用户确认后再读，不直接逐场全量读取。

- [子形态总览](#子形态总览)
- [参数](#参数)
- [各 action 用法](#各-action-用法)
- [常见错误](#常见错误)

## 子形态总览

form 只是文档和报错中的路径名称，**不是额外的 CLI 参数**。先按用户要的内容与已有来源选择一行，再填写该行参数。

| form | action | 必填业务参数 | 可选业务参数 |
|------|------|------|------|
| minutes(file) | minutes | record-file-id | lang、pwd |
| minutes(url) | minutes | share-url | lang、pwd、page-token、page-size |
| todos | todos | record-file-id | lang、pwd |
| transcript(details) | transcript | record-file-id | meeting-id、pid、limit |
| transcript(search) | transcript | record-file-id、text | meeting-id |
| transcript(url) | transcript | share-url | page-token、page-size |
| paragraphs | paragraphs | record-file-id | meeting-id |
| timeline | timeline | record-file-id | lang |

未列出的业务参数不适用。minutes 按文件/链接区分；transcript 传 share-url 走链接，传文件 ID 和 text 走检索，否则走文件正文。share-url 与 record-file-id/text 互斥；text 与 pid/limit 不能合用。operator_id/operator_id_type 由 CLI 自动处理，不自行添加。

## 参数

| 参数 | 说明 |
|------|------|
| `--action <a>` | 单选，不用逗号、数组或重复 action 组合内容 |
| `--record-file-id <id>` | 真实文件 ID |
| `--share-url <url>` | 录制访问链接，可对应多个文件；不是任意下载地址 |
| `--meeting-id <id>` | 仅表中支持的文件路径接收会议上下文 |
| `--lang <lang>` | `default`-原始语言、`zh`-简体中文、`en`-英文、`ja`-日语；minutes/todos 默认 default，timeline 不传或空值为原始语言 |
| `--pwd <pwd>` | 访问密码；仅表中支持的路径接收，缺密码时不猜测 |
| `--text <keyword>` | 非空的单文件检索关键词；不是 search 命令的 query 参数 |
| `--pid <id>` | 文件正文起始段落 ID，来自真实返回值，不是页码或 token |
| `--limit <n>` | 文件正文读取段落数，省略沿用现有服务默认；不能替换为 page-size |
| `--page-token <token>` | 仅链接路径接收，首页不传 |
| `--page-size <n>` | 仅链接路径接收，默认 5、最大 5 |

## 各 action 用法

### minutes(file) — 单文件纪要

```bash
tmeet record content --action minutes --record-file-id "file_abc123"
```

按需加 lang/pwd；文件纪要不分页。保留原 meeting_minute 业务内容，其中已有 todos 且足以回答时直接复用，不再调用 todos。纪要不是逐字稿。

### minutes(url) — 分享链接纪要

```bash
tmeet record content --action minutes --share-url "https://meeting.tencent.com/recording/xxxxx" --page-size 5
```

按链接分页取得对应文件的纪要列表，无需先取文件 ID；按需加 lang/pwd。只持有链接且只要待办时，可从返回纪要中的结构化待办读取，不为改用 todos 额外补齐文件 ID。

### todos — 单文件待办

```bash
tmeet record content --action todos --record-file-id "file_abc123"
```

只要结构化待办时用本路径，不拉取整篇纪要。返回 `data.todos[]`：

| 字段 | 说明 |
|------|------|
| content | 待办正文；按实际文本读取，不因列表符号/@前缀格式差异判定为不同任务 |
| executorList[] | 执行人列表，无执行人时为空数组 |
| executorList[].nick | 执行人昵称 |
| executorList[].openId | 对应身份标识；无法匹配时可能为空，不编造、不为补齐而查通讯录 |

结构与纪要中的 meeting_minute.todos[] 一致。空数组表示本次未返回结构化待办；历史纪要也可能缺该字段，不据此断言会议从未产生待办。内容未生成、无权限或文件 ID 无效时保留原错误，不能把无权限错误直接转为申请。

### transcript(details) — 单文件逐字稿正文

```bash
tmeet record content --action transcript --record-file-id "file_abc123" --pid "<paragraph_id>" --limit 10
```

不定位时省略 pid/limit。正文中实际返回的文字、说话人、时间与段落标识用于回答；有限范围读取不能称为全文。后续需要其他段落时使用真实定位信息，不计算 pid+1、不把 token 填到 pid；只有缺定位信息时才补查 paragraphs。读取前先按 transcript_state 判断：生成中或未生成时不调用本命令，也不重试。

### transcript(search) — 单文件内检索

```bash
tmeet record content --action transcript --record-file-id "file_abc123" --text "季度目标"
```

不接收分页或正文定位参数。命中若只有 pid/sid/offset 等位置，就按真实 pid 调 details 取正文后再引用；若已返回足够逐字稿则直接回答，不重复取正文。未知文件时才先用 `record search` 跨录制定位。

### transcript(url) — 分享链接逐字稿

```bash
tmeet record content --action transcript --share-url "https://meeting.tencent.com/recording/xxxxx" --page-size 2
```

链接逐字稿不接收 lang/pwd/text/pid/limit/meeting-id。原 data 包含 record_file_id、minutes[]、has_more、next_page_token；正文层级为 `minutes[] → paragraphs[] → sentences[] → words[]`，words 含 text、start_time、end_time，sentences 含 speaker。按 CLI 实际时间表示读取，不重复转换或凭摘要补逐字稿。

### paragraphs — 逐字稿段落列表

```bash
tmeet record content --action paragraphs --record-file-id "file_abc123"
```

含说话人与起止时间，用于段落浏览/定位。可加 meeting-id；不作为每次正文读取的固定前置步骤，不把目录、标题或位置当作发言原话。逐字稿生成中或未生成时不调用本命令，也不重试。

### timeline — 智能时间轴

```bash
tmeet record content --action timeline --record-file-id "file_abc123" --lang zh
```

返回 AI 时间轴；不需要翻译时省略 lang。章节摘要不能替代逐字稿。若读取报无权限且用户仅可查看参会期间（participants_invitees_scope 为「可查看参会期间的逐字稿」），不当作报错，给出替代：改读参会期间逐字稿（transcript/paragraphs），或引导 `record permission-apply` 申请录制权限（未确认不提交）。

## 常见错误

| 现象 | 处理 |
|------|------|
| action 缺失/非法 | 按用户目标选择一个合法 action，不猜默认或组合多值 |
| `--xxx is not supported by --action yyy (form: zzz)` | 对照 form 表，修正当前目标路径的参数；不为使用某个 flag 换成另一个文件或来源 |
| 文件 minutes 带了 page-token/page-size | 删除多余分页参数；不能为分页擅自获取分享链接扩大读取范围 |
| transcript(search) 带了 pid/limit | 检索和正文分两步；先检索，再按真实位置读正文 |
| share-url 与文件 ID/text 混传 | 按原任务保留正确来源；不轮流试分支 |
| 缺必需 ID 或密码 | 先复用已有真实值，必要时按路由查询；仍不能确定时请用户补充，不猜测 |
| closed/deleted、录制中/转码中 | 停止相关读取，说明状态 |
| 链接无效、过期或不支持 | 核对原链接或请求可用链接，不切换无关 action 试探 |
