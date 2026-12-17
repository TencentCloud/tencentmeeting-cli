# tmeet meeting attachment-download — 下载会议附件

本文件是该命令参数的唯一定义处；按 `file_id` 把会议附件下载到本地。

> 临时下载地址由服务端签发（有限 TTL），CLI 不缓存；默认**不覆盖**同名文件。

> 需要 `file_id` 时先 `tmeet meeting get`，从 `description.attachments[]` 按原文件名匹配，不要凭空构造 ID。

## 用法

```bash
# 下载到当前目录，文件名用服务端返回的 file_name
tmeet meeting attachment-download \
  --meeting-id "6953553464429888300" \
  --file-id "fid_xxx"

# 指定本地目录（不存在会自动创建），并允许覆盖已有文件
# 文件名固定使用服务端返回的 file_name
tmeet meeting attachment-download \
  --meeting-id "6953553464429888300" \
  --file-id "fid_xxx" \
  --output-dir "./downloads" \
  --overwrite
```

## 参数

| 参数 | 必填 | 默认值 | 说明 |
|------|------|--------|------|
| `--meeting-id <id>` | ✅ | — | 会议 ID |
| `--file-id <fid>` | ✅ | — | 附件 `file_id`；未知时先 `meeting get` 读 `description.attachments[]` 按文件名匹配 |
| `--output-dir <dir>` | 否 | 当前工作目录 | 本地落地目录；文件名始终使用服务端返回的 `file_name`。目录不存在时会自动创建 |
| `--overwrite` | 否 | `false` | 目标已存在时是否覆盖；未传且文件已存在 → 直接报错，不自作主张覆盖 |
