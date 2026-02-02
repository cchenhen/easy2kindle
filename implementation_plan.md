# 实施计划 - Easy2Kindle 书库管理

我们将使用 Wails (Go + React) 构建一个美观的桌面应用，实现图书管理和 Kindle 导入功能。

## 1. 环境准备 (Environment Setup) (已完成)
- **目标**: 确保开发环境就绪。
- **文件**: 无特定文件，执行终端命令。
- **操作**: 安装 Wails CLI 工具。

## 2. 项目初始化 (Project Initialization) (已完成)
- **目标**: 创建项目骨架。
- **文件**: `wails.json`, `main.go`, `frontend/`
- **操作**: 使用 `react-ts` 模板初始化项目，并清理默认的 "Hello World" 代码。

## 3. 后端开发 (Backend Development) (进行中)
- **目标**: 实现核心业务逻辑。
- **文件**:
    - `app.go`: 定义核心应用逻辑。
    - `backend/library/manager.go`: (新增) 用于管理图书元数据（存储在本地 JSON）。
    - `backend/kindle/device.go`: (新增) 用于检测 Kindle 和传输文件。
- **功能**:
    - `ImportBooks()`: 打开文件对话框，选择电子书，解析元数据并存入库。 (已完成)
    - `GetLibrary()`: 返回所有已导入图书。 (已完成)
    - `DetectKindle()`: 扫描系统挂载点寻找 Kindle。
    - `SyncToKindle(bookId)`: 将指定图书复制到 Kindle 的 `documents` 目录。

## 4. 前端开发 (Frontend Development) (进行中)
- **目标**: 构建高颜值 UI。
- **技术**: React + Vanilla CSS (Modules)。
- **文件**:
    - `frontend/src/App.tsx`: 主页面结构。(已完成)
    - `frontend/src/components/Sidebar.tsx`: 侧边栏（状态/菜单）。(已完成)
    - `frontend/src/components/BookGrid.tsx`: 图书网格展示 (需支持封面展示)。(已完成)
    - `frontend/src/components/EditBookModal.tsx`: (新增) 编辑图书元数据弹窗。(已完成)
    - `frontend/src/index.css`: 全局样式（定义 CSS 变量，深色主题，磨砂玻璃效果）。(已完成)
- **设计**:
    - 使用深色背景 (#1a1b26) 搭配霓虹色点缀。
    - 界面元素采用半透明背景和模糊效果 (backdrop-filter: blur)。
    - 交互动画流畅自然。

## 5. 功能增强 (Feature Enhancements)
- **目标**: 满足用户具体需求（封面与编辑）。
- **文件**:
    - `backend/library/library.go`: 更新 `Book` 结构体，添加 `UpdateBook` 方法。
    - `backend/epub/parser.go`: (新增) 简单的 EPUB 解析器，用于提取封面图片。
- **逻辑**:
    - **封面提取**: 导入 EPUB 时，解压读取 `OPF` 文件，找到封面图片并保存到本地 `covers` 目录。(已完成)
    - **内容编辑**: 允许用户修改标题、作者、简介，并手动更换封面图片。(已完成)
    - **章节识别**: 已添加章节自动识别功能，并支持用户在 UI 中选择不同的正则预设 (中文/英文/数字/自定义)。 (已完成)

## 6. 格式转换 (Format Conversion) (新增)
- **目标**: 支持将 TXT 格式转换为 EPUB 和 MOBI (Kindle 友好的格式)。
- **工具**: 使用 `github.com/bmaupin/go-epub` 和 `github.com/leotaku/mobi` 库。
- **文件**:
    - `epub.go`: 添加 `ConvertTxtToEpub` 函数。
    - `app.go`: 暴露 `ConvertToEpub` 方法供前端调用。
- **逻辑**:
    - 读取 TXT 内容。
    - 根据章节规则（正则）分割内容。
    - 创建 EPUB 对象，设置元数据（Title, Author, Cover）。
    - 将每个章节作为 Section 添加到 EPUB。
    - 输出 .epub 文件。
