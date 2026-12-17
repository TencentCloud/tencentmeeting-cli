# 场景：会议级查询（找会议本身）

按**已有会议线索**（会议号 / 主题 / 创建人）定位单场会议及其录制权限状态。单条命令的参数以 `references/tmeet-<cmd>.md` 为准。

> 「今天/本周/某天有哪些会」这类**按时段查日程** → 不在本块拼时间窗，按 SKILL.md「场景索引」转 `scenes/schedule-query.md`。本块只处理**已有明确会议线索**找单场会。

- [会议级查询（找会议本身）](#会议级查询找会议本身)
- [通用准则](#通用准则)

---

## 会议级查询（找会议本身）

**触发词**：这个会议号的详情 / 创建人为张三的会 / 主题带「项目评审」的会 / 上周那场 XX 会的详情

| 用户诉求 | 命令 |
|---|---|
| 有会议号/ID，要详情 + 录制权限状态 | `tmeet meeting get --meeting-code <code>` 或 `--meeting-id <id>` |
| 只有会议链接，要这场会的详情 | `tmeet meeting get --meeting-link <link>` |
| 按时间查待开始 / 进行中 | `tmeet meeting list` |
| 按时间查已结束（含录制 + `permission_status`） | `tmeet meeting list-ended`（跨度 ≤90 天） |
| 带主题 / 创建人 / 备注关键词找会议（可带时间） | `tmeet meeting search --query <kw> --query-field subject/creator/note` |

**易错点**：
- `meeting list` 不接收关键词筛选；录制列表和检索统一用 `record search`
- `meeting get` 无分页参数，但内部最多聚合 200 条；records_total_count > 200 时才需要 list-ended 按时间窗补齐
- 带时间范围 + 无明确会议线索的查询属于日程查询，不是本块

**命中录制后要读内容**：按 `records[].permission_status` / `state` 判断能否读，闸门规则见 [content-query.md · 录制读取闸门](content-query.md#录制读取闸门状态与权限)，读正文走其中「按发言人找」/「已有文件 ID 读取」。

---

## 通用准则

跨所有场景适用的硬约束。

- **搜索范围**：`meeting list-ended` 默认近 30 天且单次 ≤90 天。用户给了范围同时传明确 `--start` / `--end`。空结果只说本次范围未命中，不反复换词。
- **真实值不编造**：真实 ID、密码、token 不编造；参数从用户输入、上下文或授权查询结果取。仍缺必需信息或唯一目标有歧义时才问用户。用户要列表就直接给列表，不要求从多结果里选一个。
- **search 空结果 / 缺 records 字段 ≠ 没有录制**，也不等于可以申请权限。按会议线索定位录制后，读取内容按 [content-query.md](content-query.md) 走。
- **保持任务范围**：只为用某个参数换成无关命令。多个候选会议无法唯一确定时，请用户选择一场。
