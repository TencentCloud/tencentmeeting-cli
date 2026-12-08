# 场景：录制内容查询

按诉求选场景块。读录制前先对照 [状态闸门]。每块给出可直接执行的流程与命令，**执行前不预先通读 `references/` 对齐参数**；仅在遇到以下情况才去读对应 `references/tmeet-<cmd>.md`：(1) 命令报错指向参数非法/不支持；(2) 需要用到本文件未列出的参数。

- [检索入口选择](#检索入口选择)
- [状态闸门](#状态闸门)
- [按时段批量查内容/纪要](#按时段批量查会议内容纪要)
  - [需要全量时](#需要全量时)
- [按发言人/实体找单场发言](#按发言人找某场会议的发言)
- [按关键词找录制或纪要](#按关键词找录制或纪要不知哪场会)
- [跨会追溯同一议题](#跨会追溯同一议题)
- [跨场待办聚合](#跨场待办聚合)
- [已有文件 ID / 分享链接读内容](#已有文件-id--分享链接读内容)
- [通用准则](#通用准则)

---

## 检索入口选择

内容类诉求一律先走 `record search` 快路径，一次调用返回 `records[].record_file_id`、`subject`、`record_start_time`、`has_transcript_content`、`has_smart_minutes`、`transcript_state`、`snippets`。它的覆盖是**自己有权限且有留痕**的录制，不是全量，拿到结果后必须说明覆盖范围。

**覆盖声明模板**（先 search 后必须带，位置在结果开头或结尾，不藏在正文里）：

> 以下结果来自录制检索，只覆盖你**有权限且有留痕**的录制，命中 N 场。需要确认还有哪些会开了但没留痕、或因权限不可见 → 回复「查全量」，我再按时间段拉一遍全部已结束会议。

手上有文件 ID 或链接时按「已有文件 ID / 分享链接读内容」直接读，不走本指令。

---

## 状态闸门

快链路只能看到 `has_transcript_content` / `has_smart_minutes` / `transcript_state`。`record search` **不返回 `permission_status` 与 `state`**：返回即代表**有权限**，无需再做权限判断；也无从判断转码状态，只按下表决定读不读。四行互斥，按序匹配。

| 条件 | 处置 |
|---|---|
| `transcript_state` = 逐字稿生成中 | 不调 `transcript` / `paragraphs`，不重试 |
| `has_smart_minutes=true` | 可读纪要 |
| `has_transcript_content=true` | 可读逐字稿 |
| 两者皆 false | 该场无可用内容，不重试 |

---

## 按时段批量查会议内容/纪要

**触发词**：上周的会讲了什么 / 3 月有哪些会分别说了啥 / 这两周开过哪些会，各自结论是啥

1. `tmeet record search --start <ISO> --end <ISO>`
   - 时段无关键词也成立：不传 `--query` 即列出该时段内有权限的录制
   - 用户提到主题、议题、人名、数值时加 `--query <kw> --query-field transcript_content`（找纪要口径换 `smart_minutes`）
   - 默认近 30 天，用户给更早时段必须显式传两个端点；`has_more=true` 时用 `--page-token "<next_page_token>"` 续页（首页不传），保持 `--query`/`--query-field`/`--start`/`--end` 原样不变；`--page-size` 默认 30、上限 30
2. 按 `records[]` 分流（判定见 [状态闸门]），命中即用 `record_file_id` 读内容：

| 返回状况 | 处置 |
|---|---|
| `has_smart_minutes=true` | 读纪要（`--action minutes`） |
| 仅 `has_transcript_content=true` | 读逐字稿（`--action transcript`）取原话，再归纳 |
| 两者皆 false | 列入「无可用内容」 |

3. 交付带覆盖声明（见 [检索入口选择]）。

---

## 按发言人找某场会议的发言

**触发词**：张三在上周例会上说了什么 / 会上那个阈值是多少 / 最后定的责任人是谁

**定位维度**：`--query-field transcript_content` 可找人、数值、日期、阈值、责任人、版本号。

1. **定位会议**（有会议号/ID 就直接走 `meeting get`）
   - 有具体线索 → `tmeet record search --query <人名/数值/议题> --query-field transcript_content`，配合 `--start` / `--end` 收窄时段
   - 命中多场 → 列 `subject` + `record_start_time` 请用户选定，不自行挑
   - 只记得会议主题/创建人 → `tmeet record search --query <主题/创建人> --query-field subject/creator `，多候选请用户选
   - 有会议号/ID → `tmeet record search --query <人名/数值/议题> --query-field transcript_content --meeting-code <code> / --meeting-id <id>`
2. **处置录制**
   - 没命中，且用户确信此人在这场说过 → 转 慢链路 scene content-query-full.md 核对是否无权限/无留痕
3. **取原话**：读逐字稿（`--action transcript`），按 `paragraphs[].speaker` 过滤；匹配不到只说「可见范围内没找到此人发言」，**不断言「没说过」**。

---

## 按关键词找录制或纪要（不知哪场会）

**触发词**：有没有提到过“季度目标”的会 / 哪场会讨论过发布节奏

| 关键词属于 | 命令 |
|---|---|
| 逐字稿内容 | `tmeet record search --query <kw> --query-field transcript_content` |
| 纪要/待办/时间轴 | `tmeet record search --query <kw> --query-field smart_minutes` / `todo` / `timeline` |
| 录制主题/创建人 | `tmeet record search --query <kw> --query-field subject` / `creator` |
| 元宝笔记文本 | `tmeet minutes search --query <kw>` |
| 元宝里的某人发言 | `tmeet minutes search --query <发言人姓名>`（AI 总结，非原话） |

`record search` 只覆盖**自己有权限且有留痕**的录制。用户未限定来源时两条链路都搜，按会议去重；元宝命中标注「非原话」。时间窗见 [通用准则]。

命中后要读正文 → 「已有文件 ID / 分享链接读内容」。交付时按 [检索入口选择] 给覆盖声明。

---

## 跨会追溯同一议题

**触发词**：这个问题讲了几次、后来怎么演的 / 某方案前后哪个更被看好 / 争议双方各是什么观点

**与「按关键词找」分工**：那条答「哪些会提到过」，本条答「多场之间怎么串」。

1. **取候选会议集**
   - 有议题线索 → `tmeet record search --query <kw> --query-field transcript_content`，再补一轮 `--query-field smart_minutes`，按会议去重；有时段就带上 `--start` / `--end`
   - 要的是时段内所有会议的演进（不限议题命中）、或快路径召回不足以支撑推论 → 转 慢链路 scene content-query-full.md 拉全部已结束会议
2. **逐场取内容**：快路径命中直接用 `record_file_id` 读；只取本议题相关部分，不整场全量读
3. **按用户要的轴重组**：

| 用户要什么 | 重组方式 |
|---|---|
| 议题演进 | 按时间正序，每场一行：时间 + 会议 + 本场结论 |
| 方案倾向 | 只抽该方案相关表述按时序排，结尾给倾向判断 **+ 依据原话**；证据不足时明说不能下结论 |
| 指标变化 | 按时间列「时间 + 会议 + 数值 + 出处」，口径不同的场次标注，不强行拉平 |
| 争议还原 | 按立场分组，每条挂原话和出自哪场 |

4. **约束**：
   - 检索型入口召回不全，只能说「可见范围内找到 N 场」，**不能说「只讨论过 N 次」**
   - 命中 ≠ 同一议题，需核对上下文；拿不准的单列为「疑似相关」

---

## 跨场待办聚合

**触发词**：我最近的会议待办有哪些 / 上周的会都留了哪些 TODO

**与单文件 `--action todos` 的区别**：那条读单个文件，本条跨场归并。

1. **取候选录制**
   - 有时间窗 → `tmeet record search --start <ISO> --end <ISO> --query-field todo`，带 `--query <kw>` 可只取相关内容
   - 不知哪场 → `tmeet record search --query <kw> --query-field todo`
   - 用户要「所有开过的会都算上」→ 转 慢链路 scene content-query-full.md
2. **逐场取待办**：读 `--action todos`（纪要含待办时直接复用，见 [通用准则]）。

---

## 已有文件 ID / 分享链接读内容

**触发词**：这条录制的纪要 / 这个链接的逐字稿 / 这个文件 ID 的待办

**先过 [状态闸门]**，按目标选 action：

| 目标 | 命令 |
|---|---|
| 待办 | `tmeet record content --action todos --record-file-id <id>` |
| 纪要 | `tmeet record content --action minutes --record-file-id <id>`（或 `--share-url <url>`） |
| 逐字稿正文 | `tmeet record content --action transcript --record-file-id <id>` （或 `--share-url <url>`） |
| 逐字稿内检索 | `tmeet record content --action transcript --record-file-id <id> --text <kw>` |
| 段落目录 | `tmeet record content --action paragraphs --record-file-id <id>` |
| 时间轴 | `tmeet record content --action timeline --record-file-id <id>` |

---

## 通用准则

- **取原话**：只能引 `transcript` / `paragraphs` 真实正文，纪要/目录/时间轴/元宝都不能代替。检索只给 pid/sid/offset 时按真实 pid 再读正文，不把 token 填 pid。
- **纪要含待办就复用**：读到纪要且其中已有待办时直接使用，不再调 `todos`。
- **复用结果**：有可靠文件 ID/链接直接读，不补查会议/地址/配置。结果够回答就停。
- **保持任务范围**：content / access 每次只选一个 action；不为用某个参数换成无关 action 或更大范围的链接查询。
- **批量读取先确认**：search 命中超过 5 场、需逐场取逐字稿/纪要时，先告知场次数与耗时、建议分批并询问要全文还是要点，经用户确认后再读，不直接逐场全量读取。
- **并发读取**：同场景多个读调用互不依赖时并行，一次 ≤5 个；依赖前一次返回的（pid、next_page_token）串行。写类串行并逐个确认。
- **输出称呼**：统一称「逐字稿」；`transcript_content`、`--action transcript` 等命令字段保持英文原样。
- **真实值不编造**：ID、密码、token 不编造。仍缺必需信息或目标有歧义时才问用户；用户要列表就直接给列表。
