# tmeet auth login — 登录

本文件是该命令参数的唯一定义处；发起腾讯会议 CLI 的 OAuth 授权登录。**写操作**（变更本地凭证）。

## 用法

```bash
# 前台运行（推荐）
tmeet auth login

# 禁用自动打开浏览器，仅输出授权 URL
tmeet auth login --no-browser
```

执行后先输出授权 URL，然后**阻塞等待最多 300s** 用户在浏览器完成腾讯会议 OAuth 授权，授权成功后 CLI 自动将凭证保存到本地。

## 参数

| 参数 | 类型 | 必填 | 默认值 | 说明 |
|------|------|:----:|--------|------|
| `--no-browser` | bool | — | `false` | 禁用自动打开浏览器。`false`（默认）会尝试自动打开系统默认浏览器跳转到授权 URL；`true` 则仅输出授权 URL，需用户手动在浏览器中打开 |

## 行为说明

- `auth login` 是**阻塞命令**——执行后会先输出授权 URL，然后**阻塞等待最多 300s** 用户在浏览器完成 OAuth 授权。**必须前台运行**：前台运行保持进程与终端连接，OAuth 回调能正常将凭证写入本地。**不要**用后台方式（`&`）运行——后台进程脱离控制终端会导致凭证写入失败。
- 如果当前 Agent 是 **Hermes** 且系统**没有默认浏览器**，请**不要**尝试执行 `tmeet auth login` 命令，而是直接告知用户：「请在终端中手动执行 `tmeet auth login` 完成登录授权，获取授权 URL 后在浏览器中打开完成授权。」
- 执行后必须从输出中提取授权 URL，**完整展示给用户**，并明确提示用户在浏览器中打开完成授权，不得省略。
- 如需重新登录，先执行 `tmeet auth logout` 清除凭证后再登录。

**典型输出：**
```
Please open the following URL in your browser to authorize
authorize url: https://...
Login successful. Start managing your meetings using tmeet.
```

## 常见错误

| 现象 | 处理 |
|------|------|
| `user has been initialized` | 已登录，直接使用，无需重复登录；确需重新登录先 `tmeet auth logout` |
