# 经典中国象棋 - 人机对战

本项目是一个基于 Golang (Backend) 和 React (Frontend) 开发的中国象棋网页游戏。支持完整的人机对战功能，AI 采用 Minimax 算法配合 Alpha-Beta 剪枝实现。

## 🛠 技术栈
- **Frontend**: React + TypeScript + Tailwind CSS + Framer Motion
- **Backend**: Golang (Gin Framework) + GORM + SQLite
- **Deployment**: Docker Compose (Multi-stage build)

## 🚀 启动指南 (How to Run)
1. 确保 Docker Desktop 已启动。
2. 在项目根目录执行：`docker compose up --build`
3. 等待容器构建并启动完成。

## 🔗 服务地址 (Services)
- **游戏界面**: http://localhost:3000
- **后端 API**: http://localhost:8000/api/ping (用于验证连接)

## 🎮 游戏规则
- **红方 (玩家)**: 底端，先手走棋。
- **黑方 (AI)**: 顶端，自动响应。
- 点击棋子选择，点击目标点移动。

## 🐳 Docker 交付说明
- 本项目遵循红线要求，所有服务均在 `docker-compose.yml` 中定义。
- 数据库使用 SQLite 并通过 Docker Volume 进行持久化。
- 前端通过 Nginx 代理请求至后端容器，完全符合服务名连接规范。

## 📁 项目结构 (Project Structure)
```text
.
├── backend/               # Go 后端源码
│   ├── db/                # 数据库初始化及连接配置
│   ├── handlers/          # API 路由及处理逻辑
│   ├── logic/             # 象棋规则引擎与 AI (Minimax 算法)
│   ├── models/            # GORM 数据库结构模型
│   ├── Dockerfile         # 后端多阶段容器构建文件
│   ├── go.mod             # Go 依赖管理与兼容性定义
│   └── main.go            # 后端服务端入口
├── frontend/              # React 前端源码
│   ├── public/            # 静态资源归档
│   ├── src/               # React 组件、样式与状态管理逻辑
│   ├── nginx.conf         # Nginx 生产环境与 API 反向代理配置
│   ├── Dockerfile         # 前端 Nginx 容器构建文件
│   └── package.json       # 前端依赖清单
├── docker-compose.yml     # 容器服务编排定义
└── README.md              # 项目说明文档及启动指南
```
