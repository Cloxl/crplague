# crplague

基于 Go 和 FUSE 的目录写入转换工具。向挂载目录写入文本文件时，`LF` 会转换为 `CRLF`。

## 功能

- 仅影响指定挂载目录
- 按扩展名处理文本文件
- 跳过含 NUL 字节的数据
- 默认保留脚本 shebang
- 卸载后恢复原目录
- 统计转换次数和行数
- 提供 demo 测试目录

## 环境

- Linux 或 macOS
- Linux：FUSE 3
- macOS：macFUSE
- Go 1.22+

## 构建

```bash
go build -o crplague ./cmd/crplague
```

## 测试

```bash
go test ./...
```

## 使用

```bash
crplague demo /tmp/crplague-demo
crplague mount /tmp/crplague-demo
crplague unmount /tmp/crplague-demo
```

指定扩展名：

```bash
crplague mount --extensions=.txt,.md,.sh /tmp/target
```

转换 shebang：

```bash
crplague mount --infect-shebang /tmp/target
```

异常退出后恢复：

```bash
fusermount -u /tmp/target
crplague unmount /tmp/target
```

原始数据保存在同级的 `target.crplague-data` 目录。

## 发布

推送 `v*` 标签后，GitHub Actions 自动构建并创建 Release：

```bash
git tag v0.1.0
git push origin v0.1.0
```

产物支持 Linux、macOS 的 amd64 和 arm64 架构。

## 社区

本项目分享于 [LINUX DO](https://linux.do) —— 真诚、友善、团结、专业的技术社区。欢迎来逛逛。
