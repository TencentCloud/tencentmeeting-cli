# tmeet meeting list-add — 把会议加入我的会议列表

本文件是该命令参数的唯一定义处；把一场**已存在的**会议加入当前用户的会议列表（收藏）。

> ⚠️ **写操作（会改变当前用户的会议列表）：执行前必须按 SKILL.md「写操作确认」向用户展示目标会议与影响并获得明确确认。**

> **不新建会议、不改变会议设置**：只影响「这场会是否出现在我的会议列表里」。用户要新建会议请走 `meeting create`，要改会议信息请走 `meeting update`。

## 用法

```bash
# 通过会议码加入（会议无密码）
tmeet meeting list-add --meeting-code "123456789"

# 通过会议链接加入，会议有密码时一并传入
tmeet meeting list-add \
  --meeting-link "https://meeting.tencent.com/dm/xxxxxxxx" \
  --password "123456"
```

## 参数

| 参数 | 必填 | 默认值 | 说明 |
|------|------|--------|------|
| `--meeting-code <code>` | 二选一 | — | 会议码；**与 `--meeting-link` 互斥** |
| `--meeting-link <link>` | 二选一 | — | 会议链接（短链接）；**与 `--meeting-code` 互斥** |
| `--password <pwd>` | 否 | — | 会议密码；会议设置了密码时必须传入，否则服务端拒绝 |

> `--meeting-code` 和 `--meeting-link` 必须提供其中一个，且不能同时提供。
