# Easy2Kindle

Easy2Kindle 是一个基于 Wails (Go + React) 构建的现代化桌面电子书管理应用。它旨在提供美观、流畅的用户体验，帮助用户轻松管理本地图书库，并支持将文本文件转换为 Kindle 友好的格式。

## ✨ 核心功能

- **📚 图书管理**: 轻松导入和管理您的电子书集合（支持 TXT, EPUB, MOBI 等格式）。
- **🔄 格式转换**: 
    - 支持将 **TXT** 文本文件转换为高质量的 **EPUB** 和 **MOBI** 格式。
    - 转换过程中自动生成目录，完美适配 Kindle 阅读体验。
- **📖 智能章节识别**: 
    - 导入 TXT 文件时自动分析文本结构识别章节。
    - 内置多种章节匹配规则（如“第一章”、“Chapter 1”、数字序号等）。
    - 支持用户自定义正则表达式以适配特殊格式。
- **📝 元数据编辑**: 
    - 修改图书标题、作者、简介等信息。
    - 支持手动上传或替换图书封面图片。
- **🎨 现代化界面**: 
    - 采用深色模式（Dark Mode）设计。
    - 运用磨砂玻璃（Glassmorphism）视觉效果，界面精致美观。

## 🛠️ 技术栈

本项目使用以下技术构建：

- **Frontend**: [React](https://reactjs.org/), [TypeScript](https://www.typescriptlang.org/), [Vite](https://vitejs.dev/)
- **Backend**: [Go](https://go.dev/)
- **Framework**: [Wails](https://wails.io/)
- **核心依赖**:
    - `github.com/bmaupin/go-epub`: 用于生成 EPUB 文件。
    - `github.com/leotaku/mobi`: 用于生成 MOBI 文件。

## 🚀 快速开始

### 前置要求

在开始之前，请确保您的系统已安装：

- **Go** (推荐 1.18+)
- **Node.js** (推荐 LTS 版本)
- **Wails CLI**

### 安装与运行

1. **克隆项目**
   ```bash
   git clone <repository-url>
   cd easy2kindle
   ```

2. **安装前端依赖**
   ```bash
   cd frontend
   npm install
   ```

3. **运行开发模式**
   返回项目根目录并运行：
   ```bash
   wails dev
   ```
   应用启动后，您可以在桌面窗口中进行调试，同时也支持在浏览器中通过 `http://localhost:34115` 访问。

4. **构建生产版本**
   ```bash
   wails build
   ```
   构建完成后，可执行文件将位于 `build/bin` 目录下。

## 📂 项目结构

- **`app.go`**: 应用程序的主要入口与核心业务逻辑，定义了暴露给前端的方法。
- **`frontend/`**: 包含所有的前端代码 (React + TS)。
- **`library.go`**: 负责图书数据的存储、读取与管理。
- **`txt.go`**: 处理文本文件的读取与章节分割算法。
- **`epub.go` / `mobi.go`**: 封装了电子书格式转换的具体实现。
- **`config.go`**: 应用配置管理。

## 📝 贡献指南

欢迎提交 Issue 或 Pull Request 来改进 Easy2Kindle！

---
Created with ❤️ by Wails & React
