# tmeet tshoot log — 导出本地日志

本文件是该命令参数的唯一定义处；将本地日志打包为 zip，输出到 `~/tmeet_ts_{datetime}.zip`，用于问题排查。**只读**（可选上传）。

支持按时间范围过滤，不传时间参数则导出全部日志。

## 用法

```bash
# 导出全部日志
tmeet tshoot log

# 导出指定时间范围内的日志
tmeet tshoot log \
  --start "2026-04-10T00:00+08:00" \
  --end "2026-04-10T23:59+08:00"

# 导出日志并上传至服务器
tmeet tshoot log --upload
```

## 参数

| 参数 | 类型 | 必填 | 默认值 | 说明 |
|------|------|:----:|--------|------|
| `--start` | string | 与 `--end` 同时使用 | — | 日志查询开始时间，ISO 8601，如 `2026-03-12T14:00+08:00` |
| `--end` | string | 与 `--start` 同时使用 | — | 日志查询结束时间，ISO 8601，如 `2026-03-12T15:00+08:00` |
| `--upload` | bool | 否 | `false` | 上传日志到服务器，需已登录 |

> `--start` 和 `--end` 必须同时传入或同时不传。

## 输出

统一 JSON 包络，结果在 `data` 中：

| 场景 | `message` | `data` |
|------|-----------|--------|
| 本地导出（默认） | `output log saved` | `{"zip_path": "<zip 绝对路径>"}`，如 `/Users/xxx/tmeet_ts_20260410_153000.zip` |
| 上传（`--upload`） | `log uploaded` | `{"log_id": "<日志 ID>"}` |
| 时间范围内无日志 | `choose time range has no log` | `{}`（不生成 zip、不上传） |

- 日志文件存储在 `~/.tmeet/logs/` 目录下
- 本地导出时 zip 保存在用户主目录（`~/`）；上传时 zip 临时生成于日志目录，上传后自动删除，仅返回 `log_id`
- 上传失败返回错误 `failed to upload log, please try again 1 minute`，可稍后重试
