# tmeet record permission-apply — 预览与提交权限申请

本文件是该命令参数的唯一定义处；对无查看权限的录制发起权限申请（prepare 预览 → commit 提交）。

进入流程前，必须从 **meeting 域**命令（`meeting get` / `meeting list-ended` / `meeting search`，见 `tmeet meeting get`）取得目标 meeting_record_id 对应的 `permission_status=can_apply` 且 `state` 非录制中/转码中；prepare 不是只读查询，用户说「告诉我」「不要提交」仅覆盖 commit，不覆盖 prepare 的前置核实义务。closed/deleted 不申请；password_required 走支持 pwd 的读取路径；普通无权限错误、空结果或缺字段都不能替代此判断。

## 参数

| 参数 | 必填 | 默认值 | 说明 |
|------|------|--------|------|
| `--action <a>` | 否 | prepare | prepare 只预览，commit 正式提交并触发审批 |
| `--meeting-record-id <id>` | ✅ | — | 预览与提交保持相同录制 ID |
| `--meeting-id <id>` | 否 | — | 已有会议上下文时提供，前后保持一致 |

## 用法

```bash
# 预览，action 省略时也是 prepare
tmeet record permission-apply --action prepare --meeting-record-id "record_abc123"

# 展示有效预览、取得用户明确确认后才能提交
tmeet record permission-apply --action commit --meeting-record-id "record_abc123"
```

## 响应关键字段

以下为业务 data 中的字段路径：

| 阶段 | 字段 | 用途 |
|------|------|------|
| prepare | preview.meeting_record_id | 核对目标 |
| prepare | preview.approval_name / preview.subject | 申请类型、会议标题 |
| prepare | preview.file_owner / preview.apply_note / preview.applicant | 所有者、备注、申请人；展示给用户确认 |
| prepare | expires_in | 预览有效秒数，以返回值为准 |
| commit | unique_id / status / message | 申请 ID、状态、说明 |
| commit | approval_url / share_text | 供用户查看的审批链接和说明，不自动向他人发送 |

预览过期时重新 prepare，并核对目标、身份和拟提交信息；原确认仍有效且内容一致时复用，发生变化则重新确认。commit 结果未知时不自动重提，不增加 stage 或 confirm-token 参数。
