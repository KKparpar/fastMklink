<div align="center">

# fastMklink

**Windows 符号链接快捷工具**
*一个轻量级的 Windows 符号链接（`mklink`）图形界面工具*

中文 · [English](README.en.md)

</div>

---

一个基于 [Wails](https://wails.io) 3 + Vue 3 + [daisyUI](https://daisyui.com) 5（Tailwind CSS 4）的 Windows 桌面小工具，用图形界面快速创建 `mklink` 符号链接，免去命令行手动拼路径。

## 功能

- **四种链接类型**：文件符号链接（`mklink`）、目录符号链接（`/D`）、目录联接（`/J`）、硬链接（`/H`）
- **多种添加源方式**：从资源管理器拖入文件/文件夹、打开系统选择对话框、直接粘贴路径
- **自动预填**：自动识别源类型并切换推荐的链接类型，自动填写目标目录和链接名称
- **命令预览**：创建前显示实际将执行的 `mklink` 命令，可一键复制
- **名称冲突保护**：目标已存在同名文件时停止创建，提供建议名称一键重试或取消
- **权限自检**：启动时检测符号链接权限（管理员 / 开发者模式），不足时给出提示并可一键以管理员身份重启
- **历史记录**：独立页面记录成功与失败的操作，支持复用配置（一键跳回创建页填充）、在资源管理器中定位
- **快捷操作**：`Ctrl + Enter` 创建链接；目标目录和链接类型会被记住
- **配色方案**（配置页）：内置白天、黑夜两套主题（定制 daisyUI `light`/`dark`）；也可自定义背景、面板、文字、强调色 4 种颜色，自动派生全部语义色变量
- **导入 CSS 配色**：可导入任意 `.css` 文件覆盖界面配色，内容复制为程序内快照，原文件移动或删除不受影响；支持重新加载与一键移除

## 开发环境要求

- Go 1.26+
- Node.js 22+（含 npm）
- [Wails CLI v3](https://wails.io/docs/gettingstarted/installation)：`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`

## 开发

```bash
# 安装前端依赖
cd frontend && npm install

# 开发模式（Go + 前端热重载）
wails3 dev

# 修改 Go 服务方法后，重新生成 TypeScript 绑定
wails3 generate bindings -ts .
```

## 构建

```bash
wails3 build
```

生成的程序位于 `bin/fastmklink.exe`，单文件绿色便携，无需安装。

## 关于权限

创建**符号链接**（文件/目录）通常需要管理员权限，或开启 Windows 的「开发者模式」（设置 → 系统 → 对于高级用户）。
**目录联接**（`/J`）和**硬链接**（`/H`）一般不需要提权。
如果创建失败，结果面板会显示 `mklink` 的原始错误信息及对应提示。

## 本地存储

- 历史记录：`%APPDATA%\fastMklink\history.json`
- 导入的配色 CSS 快照：`%APPDATA%\fastMklink\theme.css`
- 配色与偏好：`localStorage`（键名 `fastmklink:theme`、`fastmklink:targetDir`、`fastmklink:linkType`）

## 鸣谢

- 应用框架：[Wails](https://wails.io) 3（Lea Anthony，MIT 协议），用 Go 后端 + 系统 WebView 构建轻量桌面应用
- UI 组件与主题：[daisyUI](https://daisyui.com) 5（Saad Eghei，MIT 协议），构建于 Tailwind CSS 4 之上；入口样式见 `frontend/src/style.css`
