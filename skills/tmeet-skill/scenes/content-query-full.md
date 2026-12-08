# 场景：录制内容全量查询（慢链路）

**只在以下情况进入本文件**：用户明确要「全量 / 一场不漏 / 包含我没有权限的会 / 哪些会开了但没内容」，要按会清点场次，或内容快路径结果与用户描述明显不符。

**否则不要读本文件**——日常内容查询走 `content-query.md` 的快路径即可（入口见 SKILL.md 场景索引）。

本链路慢在：先翻页拉全部已结束会议，再逐场读内容，且要处理无权限、转码中、无留痕的场次。

- [步骤 1：拉全部已结束会议](#步骤-1拉全部已结束会议)
- [步骤 2：逐场分流](#步骤-2逐场分流)
- [权限闸门（permission_status）](#权限闸门permission_status)
- [元宝笔记兜底的两个必填点](#元宝笔记兜底的两个必填点)
- [输出格式](#输出格式)
- [退回快链路的时机](#退回快链路的时机)

---

## 步骤 1：拉全部已结束会议

1. `tmeet meeting list-ended --start <ISO> --end <ISO>`
   - 跨度 >90 天自行拆段，相邻端点连续（前段 `--end` = 后段 `--start`），不要先撞 `190004` 再拆
   - **不传 `--start` / `--end` 只回最近 30 天**，用户问更早的时段必须显式传两个端点
   - `--page-size` 默认 30、上限 30；`has_more=true` 时用 `--page-token <next_page_token>` 翻页

## 步骤 2：逐场分流

对返回的每场 `meeting_info_list[].records[]` 按状态与权限处置：

| 状况 | 处置 |
|---|---|
| `state` 录制中 / 转码中 | 跳过本场，告知「还在生成，一般几分钟到十几分钟，稍后再问」，不重试 |
| `state` 转码完成 | `permission_status` 为 `can_view` → `tmeet record content --action minutes --record-file-id <id>` 取录制纪要；其余取值 → 按下方权限闸门 |
| `permission_status` = `can_apply` | **不批量申请**；按下方元宝兜底 |
| `permission_status` = `closed` / `deleted` / `password_required` | 不读录制也不申请；按下方元宝兜底，取不到列为「本场无可用内容」 |

## 权限闸门（permission_status）

`permission_status` **只由 `meeting list-ended` / `meeting get` 返回**；`record search` 不返回此字段，也不返回 `state`，快路径无需做权限判断（返回即代表有权限）。

| 取值 | 处置 |
|---|---|
| `can_view` | 直接读 |
| `can_apply` | 有 `records[].url` 时先给链接并询问是否申请；确认后走 `tmeet record permission-apply`（prepare → 确认 → commit）。无链接直接 prepare |
| `closed` / `deleted` | 告知无法查看，不申请 |
| `password_required` | 仅在支持 `--pwd` 的路径处理 |

## 元宝笔记兜底的两个必填点

- `tmeet minutes get --meeting-id <meeting_id>`
- `--meeting-id` 取该条的 `meeting_id`，**不是 `meeting_code`**
- 条目带 `sub_meeting_id`（周期性会议实例）时**必须同时传 `--sub-meeting-id`**，否则返回该周期会下全部元宝笔记（可能上百条），无法对到本场
- 兜底内容对用户标注**「非原话」**

## 输出格式

- 按会议分组，每场标注来源：录制纪要 / 元宝笔记 / 无可用内容
- 任一场走兜底时，开头统一提示「XX 场无录制权限，已用元宝笔记替代」

## 退回快链路的时机

- **用户要原话**：元宝笔记不能冒充原话，退回 `can_apply` 流程（给链接 + 询问是否申请）
- **用户明确要申请权限**：同上，走 `record-permission.md` 的 `permission-apply`（prepare → 确认 → commit）
- **用户只是想看某几场的内容**：不必走完整量，回到 `content-query.md` 快路径按需读
