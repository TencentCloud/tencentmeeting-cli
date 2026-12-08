# tmeet record settings-set — 修改智能录制配置

本文件是该命令参数的唯一定义处；按 record-file-id 修改**单个录制文件**的逐字稿和 AI 录制开关。

它用于文件级配置，不用于设置预约会议的自动录制，也不用于修改分享权限。

> ⚠️ **写操作**：先按需取得配置，展示目标文件、拟改值及联动影响，用户明确确认后执行。

## 参数

| 参数 | 必填 | 说明 |
|------|------|------|
| `--record-file-id <id>` | ✅ | 文件 ID |
| `--subtitle-switch <n>` | 至少一项 | `1`-关闭、`2`-开启逐字稿 |
| `--enable-ai-switch <n>` | 至少一项 | `1`-关闭、`2`-开启 AI 录制 |

开启 AI 会一并开启逐字稿；关闭逐字稿会一并关闭 AI。不要传相互矛盾的目标值，写后按实际状态核对，不仅根据入参推断成功。

查询当前配置用 `record access --action settings --record-file-id`。只在缺少所需当前状态或写入结果未能确认时补查，已有可靠结果则复用。

开关状态不等于内容已生成。当前接口说明未确认开启开关是否会为历史录制补生成逐字稿、重新生成纪要或何时完成；不能仅凭配置修改成功作此承诺。用户需要内容时，按需用对应 content action 读取实际结果。

## 用法

```bash
# 已确认后同时开启
tmeet record settings-set --record-file-id "file_abc123" --subtitle-switch 2 --enable-ai-switch 2
```
