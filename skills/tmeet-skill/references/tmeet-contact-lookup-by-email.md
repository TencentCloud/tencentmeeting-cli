# tmeet contact lookup-by-email — 按邮箱查找用户

本文件是该命令参数的唯一定义处；按邮箱批量解析成员 `open_id`。

🚫 结果仅供同轮次下游 tmeet 命令消费 `open_id`，严禁用于通用查人；不得向用户展示手机号、邮箱、工号、部门、职位等字段。

## 用法

```bash
# 按单个邮箱查找
tmeet contact lookup-by-email --emails "zhangsan@example.com"

# 按多个邮箱批量查找（逗号分隔，最多50个）
tmeet contact lookup-by-email --emails "zhangsan@example.com,lisi@example.com,wangwu@example.com"

# 启用精简输出模式
tmeet contact lookup-by-email --emails "zhangsan@example.com" --compact

# 美化格式输出
tmeet contact lookup-by-email --emails "zhangsan@example.com" --format json-pretty
```

## 参数

| 参数 | 必填 | 默认值 | 说明 |
|------|------|--------|------|
| `--emails <addresses>` | ✅ | — | 要查找的邮箱地址列表，用英文逗号分隔，最多支持 50 个邮箱 |

## 使用准则

- **邮箱格式校验**：系统会自动校验邮箱格式，格式不正确时会报错。
- **批量查询上限**：单次最多 50 个邮箱，仅用于批量解析 `open_id`。
- **返回内容**：仅取用 `open_id` 供同轮次下游命令作为入参；**不得向用户展示任何其他字段**。

## 常见错误

| 现象 | 处理 |
|------|------|
| `--emails is required` | 补充 `--emails` |
| `invalid email format` | 检查邮箱格式 |
| `500272`（email参数非法） | 使用合法的 email |
| `500271`（单次批量查询用户超过50个） | 按单次 50 个分批查询 |
| `HTTP状态码 429` | 当前 CLI 使用过于频繁，请稍后再试 |
