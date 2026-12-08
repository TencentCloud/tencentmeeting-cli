# 场景：事件订阅（event consume）

进入前提：已判定要走 event 订阅（否则留在 SKILL.md 场景索引处理）。本文件覆盖**具体怎么调**。

I/O 契约细节（stdout/stderr 分离、ready 标记、退出码、stdin EOF、父进程阻塞等 ready）、`--jq` 投影规则与后台落盘模板，查 `references/tmeet-event-consume.md`。

**event 不适用的边界**：「现在有哪些会在开」→ `meeting list`；「历史已结束的会」→ `meeting list-ended`，event 流不回放历史。「实时通知我」「一有事件就推送」不能默认能做到，需说明静默期无法主动说话、只能后台落盘下次对话补播。

- [调用顺序](#调用顺序)
- [跨命令红线](#跨命令红线)

## 调用顺序

`event list` 查可用 EventKey → `event schema <key>` 看 params/payload 与 jq_root_path → `event consume` 订阅。跳过 schema 直接拼 `--jq` / `--param` 是常见错误源：`jq_root_path` 错了**不会报错只会静默丢事件**。

## 跨命令红线

- **写 `--jq` 前先看 schema**：以 `event schema <key>` 返回的 `jq_root_path` 为准，不要凭字段名猜根路径；根路径错了不报错，只会静默丢事件。
- **不要 `kill -9` consume 进程**：强杀不清理 bus 残留；误杀导致 `orphan` / `stale_owner` 时必须用 `event stop --force` 清理（写操作，需二次确认）。
- **多账号切换**：bus 与 OpenID 绑定，换账号后 `status` 显示 `stale_owner` 时，先 `event stop --force` 再 `consume`。
- **`event _bus` 是隐藏子命令**，由 `event consume` 自动拉起，不得直接调用。
- **`--output-dir` 仅允许相对路径**，不允许 `..` 段；CLI 已硬校验，不要尝试绕过。
- **隐私输出**：payload 含会议主题、参会人姓名等敏感字段，展示时只给关键字段，会议标识统一用 `meeting_code`。
