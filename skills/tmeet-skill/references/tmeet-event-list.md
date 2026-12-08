# tmeet event list — 列出可订阅的 EventKey

本文件是该命令参数的唯一定义处；读取本地内置注册表，不发起任何远程调用。

## 用法

```bash
# 列出全部 EventKey
tmeet event list

# 仅展示 meeting 域下的 EventKey，并以缩进格式输出
tmeet event list --domain meeting --format json-pretty
```

## 参数

| 参数 | 类型 | 必填 | 默认值 | 说明 |
|------|------|:----:|--------|------|
| `--domain` | string | — | — | 仅展示该 domain 下的 EventKey（如 `meeting`）；未知 domain 会以退出码 1 返回并提示已知 domain 列表 |

## 输出字段

| 字段 | 说明 |
|------|------|
| `key` | EventKey 名称，例如 `meeting.started` |
| `domain` | 所属 domain，例如 `meeting` |
| `description` | 简短描述 |
