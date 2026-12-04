# fastMklink

一个基于 Wails 3 + Vue 3 + [daisyUI](https://daisyui.com) 5（Tailwind CSS 4）的 Windows 小工具，用来快速创建 `mklink` 符号链接。

## 功能

- **多种链接类型**：文件符号链接（`mklink`）、目录符号链接（`/D`）、目录联接（`/J`）、硬链接（`/H`）
- **多种添加源方式**：从资源管理器拖入文件/文件夹、打开系统选择对话框（支持多选）、直接粘贴路径
- **自动预填**：自动识别源类型并切换链接类型，自动填写目标目录和链接名称
- **批量创建**：一次选择多个文件/文件夹，按各自名称批量创建链接
- **命令预览**：创建前显示实际将执行的 `mklink` 命令，可一键复制
- **左侧菜单栏**：「创建链接」「历史记录」「配置」三个页面
- **历史记录**：独立页面，记录成功与失败的操作，支持复用配置（一键跳回创建页填充）、在资源管理器中定位
- **快捷操作**：`Ctrl + Enter` 创建链接；目标目录和链接类型会被记住
- **配色方案**（配置页）：基于 daisyUI 主题系统，内置白天、黑夜两套方案（定制 `light`/`dark` 主题），默认白天；也可自定义背景、面板、文字、强调色 4 种颜色——自动派生全部语义色变量写入 `custom` 主题，自动保存到本地
- **导入 CSS 配色**：可导入任意 `.css` 文件覆盖界面配色（如自定义 daisyUI 语义色变量），内容复制为 `%APPDATA%\fastMklink\theme.css` 快照，原文件移动或删除不影响已导入的配色；支持从原文件重新加载与一键移除恢复
- **UI 组件**：card、btn、input、join、alert、toast、list、badge、kbd、fieldset 等均使用 daisyUI 5 组件类

## 开发

```bash
# 安装前端依赖
cd frontend && npm install

# 开发模式（Go + 前端热重载）
wails3 dev

# 重新生成 TypeScript 绑定（修改 Go 服务后）
wails3 generate bindings -ts .
```

## 构建

```bash
wails3 build
```

生成的程序位于 `bin/fastmklink.exe`。

## 关于权限

创建**符号链接**（文件/目录）通常需要管理员权限，或开启 Windows 的「开发者模式」。
**目录联接**（`/J`）和**硬链接**（`/H`）一般不需要提权。
如果创建失败，结果面板会显示 `mklink` 的原始错误信息及对应提示。

## 本地存储

- 历史记录：`%APPDATA%\fastMklink\history.json`
- 导入的配色 CSS 快照：`%APPDATA%\fastMklink\theme.css`
- 配色与偏好：`localStorage`（键名 `fastmklink:theme`、`fastmklink:targetDir`、`fastmklink:linkType`）

## 鸣谢

- 应用框架：[Wails](https://wails.io) 3（Lea Anthony，MIT 协议），用 Go 后端 + 系统 WebView 构建轻量桌面应用
- UI 组件与主题：[daisyUI](https://daisyui.com) 5（Saad Eghei，MIT 协议），构建于 Tailwind CSS 4 之上；入口样式见 `frontend/src/style.css`

