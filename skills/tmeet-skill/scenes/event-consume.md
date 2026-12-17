# 场景：事件订阅（event consume）

进入前提：已判定要走 event 订阅（否则留在 SKILL.md 场景索引处理）。本文件只讲**什么时候用、按什么顺序调**；命令参数、输出、就绪判断与异常处理查 `references/tmeet-event-consume.md`。

**event 不适用的边界**：「现在有哪些会在开」→ `meeting list`；「历史已结束的会」→ `meeting list-ended`，event 流不回放历史。「实时通知我」「一有事件就推送」不能默认能做到，需说明静默期无法主动说话、只能后台落盘下次对话补播。

## 调用顺序

`event list` 查可用 EventKey → `event schema <key>` 看 params/payload 与 jq_root_path → `event consume` 订阅。跳过 schema 直接拼 `--jq` / `--param` 是常见错误源。

## 跨命令红线

- **`event _bus` 是隐藏子命令**，由 `event consume` 自动拉起，不得直接调用。
- **多账号切换**：bus 与 OpenID 绑定，换账号后 `event status` 显示 `stale_owner` 时，先 `event stop --force`（写操作，需二次确认）再 `consume`。
- **`event stop` 会影响同账号下所有 consumer**：只想结束自己拉起的订阅时用 `kill <pid>`，不要用 `event stop`。
