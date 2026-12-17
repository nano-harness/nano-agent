# Changelog

[English](./CHANGELOG.md)

nano-agent 的所有重要变更都将记录在本文件中。

格式基于 [Keep a Changelog](https://keepachangelog.com/en/1.0.0/)，
本项目遵循 [语义化版本](https://semver.org/spec/v2.0.0.html)。

## [Unreleased]

## [v0.1.2] - 2026-12-17

### 修复

- 从实际执行的 Cobra 实例读取 `--config`，让 `config validate` 在校验失败时返回非零退出码，并加载 ACP 向导写入的用户级 `~/.nano/.env`。
- V2 审批处理器拒绝调用时，现在会发送标准的 `tool_result` 和已取消的工具使用事件。
- cron E2E 改用合法的调度表达式，并通过 `RunTaskNow` 验证立即执行。

## [v0.1.1] - 2026-12-13

### 安全

- 显式后台命令及超时转后台命令现在与前台命令共用沙箱和过滤后的环境，并在正常结束、终止及关闭时执行沙箱清理。
- 始终阻断规范化用户 HOME 下的敏感目录及其符号链接路径，同时按路径段边界匹配，避免误伤相似前缀目录。
- 配置输出默认递归脱敏；只有显式指定 `--show-secrets` 的 `config show` 才显示秘密，set 命令和 ACP 配置向导不再回显秘密。
