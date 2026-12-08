# tmeet meeting cancel — 取消会议

本文件是该命令参数的唯一定义处；取消普通会议、周期性会议的某场子会议或整场周期性会议。**写操作，取消不可恢复**，执行前必须取得用户确认。

## 用法

```bash
# 取消普通会议
tmeet meeting cancel --meeting-id "100000000"

# 取消周期性会议的某个子会议
tmeet meeting cancel \
  --meeting-id "100000000" \
  --sub-meeting-id "200000001"

# 取消整场周期性会议
tmeet meeting cancel \
  --meeting-id "100000000" \
  --meeting-type 1
```

## 参数

| 参数 | 必填 | 默认值 | 说明                                   |
|------|------|--------|--------------------------------------|
| `--meeting-id <id>` | ✅ | — | 会议 ID                                |
| `--sub-meeting-id <id>` | 否 | — | 子会议 ID（取消周期性会议的某场时使用）                |
| `--meeting-type <n>` | 否 | `0` | `0`-普通会议，`1`-周期性会议；取消整场周期性会议时必须传 `1` |
