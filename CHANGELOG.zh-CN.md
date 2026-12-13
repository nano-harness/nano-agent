# Changelog

[English](./CHANGELOG.md)

nano-agent 的所有重要变更都将记录在本文件中。

格式基于 [Keep a Changelog](https://keepachangelog.com/en/1.0.0/)，
本项目遵循 [语义化版本](https://semver.org/spec/v2.0.0.html)。

## [Unreleased]

## [v0.1.1] - 2026-12-13

### 安全

- 显式后台命令及超时转后台命令现在与前台命令共用沙箱和过滤后的环境，并在正常结束、终止及关闭时执行沙箱清理。
- 始终阻断规范化用户 HOME 下的敏感目录及其符号链接路径，同时按路径段边界匹配，避免误伤相似前缀目录。
- 配置输出默认递归脱敏；只有显式指定 `--show-secrets` 的 `config show` 才显示秘密，set 命令和 ACP 配置向导不再回显秘密。
