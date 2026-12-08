# tmeet record access — 查访问信息与配置

本文件是该命令参数的唯一定义处；查询录制的地址、分享配置、授权成员、智能配置与查看权限档位。**只读**。

每次必填一个 action，只查需要的一项，不同时补齐全部配置。

| action | 返回内容 | 必填参数 | 可选参数 |
|------|------|------|------|
| address | 播放/下载地址 | meeting-record-id | page-token、page-size（默认/最大 30） |
| sharing | 当前分享配置；含参会人/受邀人可查看范围 current.participants_invitees_scope（文案原样转述） | meeting-record-id | — |
| members | 已授权成员 | meeting-record-id | page-token；不接收 page-size |
| settings | 智能录制配置 | record-file-id | — |
| participant-permission | 参会人和受邀人查看权限档位（仅录制创建者可查询）；返回的档位 1~5 含义见 [tmeet-record-share-set.md](tmeet-record-share-set.md) 的 participant-perm 表 | meeting-record-id | — |

## 用法

```bash
tmeet record access --action address --meeting-record-id "record_abc123"
tmeet record access --action sharing --meeting-record-id "record_abc123"
tmeet record access --action members --meeting-record-id "record_abc123"
tmeet record access --action settings --record-file-id "file_abc123"
tmeet record access --action participant-permission --meeting-record-id "record_abc123"
```

以上五条是互相独立的用法示例，不是执行清单。录制 ID 可来自 `record search` 或会议录制信息；文件 ID 用于 settings。address 也支持非会议场景，已有录制 ID 时无需先查会议。view_address 用于录制访问，其他媒体地址按实际用途使用，不承诺永久有效。

`participant-permission` 仅录制创建者可查询（后端校验），与 `record share-set --action participant-permission`（写入档位）是两个方向的独立操作；已有可靠的当前档位就复用，不重复查询。非创建者被后端拒绝时说明限制，不反复重试。

修改分享、成员或智能配置前，只在缺少必要当前状态时查询对应 action；已有足够且有效的结果就复用。settings 中的未知状态不能自动解释成关闭。

展示授权成员按 SKILL.md「响应处理规则 → 成员回显」。

## 常见错误

| 现象 | 处理 |
|------|------|
| access participant-permission 报非创建者无权限 | 说明仅录制创建者可查询，请创建者操作，不反复重试 |
| 链接无效、过期或不支持 | 核对原链接或请求可用链接，不切换无关 action 试探 |
