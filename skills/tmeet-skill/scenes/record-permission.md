# 场景：录制权限控制（查询 + 修改）

录制分享权限、观看范围与智能录制开关的查询与修改，以及录制权限申请。单条命令的参数以 `references/tmeet-<cmd>.md` 为准。

- [录制权限与配置查询](#录制权限与配置查询)
- [录制权限与配置修改](#录制权限与配置修改)
- [通用准则](#通用准则)

---

## 录制权限与配置查询

**触发词**：看看这个录制谁有权限 / 这个录制谁能看 / 分享配置是怎样的 / AI 录制开着吗 / 播放地址给我

| 用户诉求 | 命令 |
|---|---|
| 查播放地址 | `tmeet record access --action address --meeting-record-id <id>` |
| 查分享配置、参会人可查看范围 | `tmeet record access --action sharing --meeting-record-id <id>`（读 `current.participants_invitees_scope` 原样转述） |
| 查已授权成员 | `tmeet record access --action members --meeting-record-id <id>` |
| 查参会人/受邀人查看权限（仅创建者） | `tmeet record access --action participant-permission --meeting-record-id <id>` |
| 查逐字稿/AI 录制开关 | `tmeet record access --action settings --record-file-id <id>` |

**易错点**：
- `participant-permission` 仅录制创建者可查，被拒绝时说明限制，不重试
- settings 中的未知状态不能自行解释成关闭

查完成要求**读内容**（纪要/逐字稿/待办）→ 按 SKILL.md 场景索引转 content-query.md。

---

## 录制权限与配置修改

**触发词**：改一下分享权限 / 申请某场录制权限 / 关掉这场会的 AI 录制 / 把观看权限调成仅参会人 / 加一个人进授权成员

| 用户诉求 | 命令 |
|---|---|
| 修改分享模式/成员 | `tmeet record share-set --action sharing`（`--action` 可省略） |
| 设置参会人/受邀人查看权限档位（仅创建者） | `tmeet record share-set --action participant-permission --participant-perm <1~5>`；与 sharing 参数互斥 |
| 修改逐字稿/AI 录制开关 | `tmeet record settings-set --record-file-id <id> --subtitle-switch <1-2> / --enable-ai-switch <1-2>` |
| 申请录制权限 | `tmeet record permission-apply`：prepare → 展示预览 → 用户确认 → commit |

**流程**：缺必要当前状态才查，已有可靠结果直接复用 → 展示具体变更与影响 → 用户确认 → 执行 → 回显结果。

**易错点**：
- `--participant-perm <1~5>` 的档位含义见 `references/tmeet-record-share-set.md` 的 participant-perm 表；说明档位含义及仅创建者可设置
- `--subtitle-switch <1-2> / --enable-ai-switch <1-2>` 的开关含义见 `references/tmeet-record-settings-set.md`
- 录制中/转码中不申请权限
- `permission-apply` 的 prepare 不是只读查询，用户说「告诉我」「不要提交」时要区分清楚

---

## 通用准则

跨所有场景适用的硬约束。

- **写操作串行确认**：`share-set` / `settings-set` / `permission-apply` 逐个执行，先展示具体权限、成员或配置变更及联动，取得用户真实确认后再执行，不自问自答、不代选。
- **范围变化重新确认**：已有确认覆盖同一目标和变更时可复用；目标或变更范围变化时重新确认。
- **部分成功按子操作核对**：接受部分成功，不能把非零退出当成全部失败后整批重跑；提交超时或结果未知时先核对状态，不盲目重复提交。
- **真实值不编造**：真实 ID、密码、token 不编造；参数从用户输入、上下文或授权查询结果取。仍缺必需信息或唯一目标有歧义时才问用户。
- **输出称呼**：面向用户统一称「逐字稿」；`transcript_content`、`--action transcript` 等命令和字段名保持英文原样。
