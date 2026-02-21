## 概述

这是一个百度网盘命令行客户端，支持两种使用方式：

- 直接执行子命令（如 `bdpan login`、`bdpan download`）
- 启动交互式终端（直接运行 `bdpan`）

项目核心能力包括：登录鉴权、文件列表、上传下载、删除重命名、同步与备份、日志查看、缓存清理。

## 项目结构

```text
bdpan-cli/
├── cmd/                      # Cobra 命令入口层（所有 CLI 命令定义）
│   ├── bdpan/main.go         # 程序主入口
│   ├── root.go               # 根命令、全局参数、生命周期钩子
│   ├── login.go              # 登录命令
│   ├── list.go               # 文件列表命令
│   ├── info.go               # 文件详情命令
│   ├── upload.go             # 上传命令
│   ├── download.go           # 下载命令
│   ├── delete.go             # 删除命令
│   ├── rename.go             # 重命名命令
│   ├── refresh.go            # 刷新网盘数据命令
│   ├── backup.go             # 备份命令
│   ├── sync*.go              # 同步命令（sync/add/exec）
│   ├── config.go             # 打印配置命令
│   ├── log.go                # 日志追踪命令
│   └── clean.go              # 缓存清理命令
├── internal/
│   ├── handler/              # 业务编排层（登录、文件操作）
│   ├── qrcode/               # 二维码下载与终端渲染
│   ├── terminal/             # 交互式终端 UI
│   ├── downloader/           # 下载器与进度 UI
│   ├── config/               # 配置读取、access 持久化
│   ├── model/                # 数据模型与数据库操作
│   ├── logger/               # 日志初始化
│   └── ...
├── pkg/
│   ├── bdtools/              # 百度网盘文件工具函数
│   └── whitetea/             # 交互组件扩展
├── configs/                  # 示例配置
├── docs/                     # 产品需求与任务文档
├── scripts/                  # 辅助脚本
├── README.md                 # 使用说明
└── AGENTS.md                 # 协作规范与结构说明
```

## 配置文件

### config.yml

- 默认路径：`~/.config/bdpan-cli/config.yml`
- 可通过全局参数 `--config` / `-c` 指定

### access.json

- 用于存储 `access token`
- 路径优先读取 `config.yml` 的 `app.accessPath`
- 未配置时默认落在 `config.yml` 同目录

## 命令与参数说明

以下参数为当前项目中可直接使用的命令参数。

### 全局参数（所有命令通用）

- `--verbose, -V`：开启详细日志输出
- `--config, -c <path>`：指定配置文件路径
- `--path, -p <remote_path>`：指定网盘路径（默认 `/`）

### login

- 用途：执行二维码登录并拉取用户信息、配额信息
- 参数：无

### list

- 用途：分页展示目录文件
- 参数：
- `--page, -P <int>`：页码，默认 `1`
- `--limit, -l <int>`：每页条数，默认 `10`

### info

- 用途：展示单个文件详情
- 参数：无（通过位置参数传入文件路径）

### upload

- 用途：上传本地文件/目录到网盘路径
- 参数：
- `--local, -l <path>`：本地文件或目录路径
- `--rewrite, -r`：覆盖同名文件（上传文件夹时内部会强制覆盖）

### download

- 用途：下载网盘文件到本地
- 参数：
- `--output-dir, -d <dir>`：输出目录，默认 `~/Downloads`
- `--output-path, -o <file>`：输出文件完整路径（优先级高于 `--output-dir`）
- `--sync`：同步下载模式
- `--recursion, -r`：递归下载目录

### delete

- 用途：删除文件（支持 fsid 或路径）
- 参数：
- `--yes, -y`：跳过确认，直接执行删除

### rename

- 用途：重命名文件
- 参数：无（使用位置参数 `[path] [newname]`）

### refresh

- 用途：刷新目录缓存，支持同步网盘
- 参数：
- `--sync, -s`：刷新时同步远端数据

### backup

- 用途：将本地目录备份到网盘目录，自动生成时间戳目录
- 参数：
- `--local, -l <dir>`：本地目录

### sync

- 用途：同步任务管理与执行
- 参数：
- `--id <task_id>`：指定同步任务 ID
- `--delete`：删除指定同步任务
- `--list`：列出所有同步任务

### sync add

- 用途：新增同步任务
- 参数：
- `--remote, -r <remote_dir>`：网盘目录
- `--local, -L <local_dir>`：本地目录
- `--hide, -H`：包含隐藏文件
- `--backup`：以备份模式创建任务

### sync exec

- 用途：执行同步任务
- 参数：
- `--once, -o`：仅执行一次
- `--id <task_id>`：仅执行指定任务

### config

- 用途：输出当前配置（YAML）
- 参数：无

### log

- 用途：追踪日志文件，默认先输出末尾若干行再持续 follow
- 参数：无

### clean

- 用途：清理缓存目录内容（保留缓存目录本身）
- 参数：无

## Makefile

### install

将 `bdpan` 安装到 `GOPATH`。

```bash
make install
```

### install-completion

安装 zsh 补全脚本到 `~/.zsh/completions/_bdpan`。

```bash
make install-completion
```

确保 `~/.zshrc` 已包含：

```zsh
fpath=(~/.zsh/completions $fpath)
autoload -U compinit && compinit
```

## 最近功能变更

- `login` 二维码渲染已优化为高对比黑白背景块，并强化静区（quiet zone）
- 去除二维码装饰边框，降低扫码器误识别概率
- `login` 二维码渲染会根据终端可用高度自适应缩放，保证二维码尽量在单屏内展示
