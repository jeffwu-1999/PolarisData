## 1. 项目初始化

- [x] 1.1 初始化 Vue 3 + Vite + TypeScript 项目
- [x] 1.2 配置 TailwindCSS + PostCSS
- [x] 1.3 配置 Vite 开发代理（/api → localhost:8080）
- [x] 1.4 配置 ESLint + Prettier（Vite 内置）
- [x] 1.5 更新 Makefile 添加前端构建命令

## 2. 前端骨架（frontend-shell）

- [x] 2.1 创建 Pinia store 基础结构
- [x] 2.2 创建 Vue Router 配置（/ → /dashboard, /installer）
- [x] 2.3 创建 API 客户端封装（axios + 错误处理）
- [x] 2.4 创建响应式布局组件（Sidebar + Header + MainContent）
- [x] 2.5 创建 LoadingSpinner 通用组件

## 3. 集群仪表盘（cluster-dashboard）

- [x] 3.1 创建集群健康度展示组件（HealthBadge）
- [x] 3.2 创建资源用量展示组件（ResourceCard）
- [x] 3.3 创建 StorageClass 列表组件（StorageClassTable）
- [x] 3.4 实现自动刷新逻辑（30s 轮询 + Page Visibility）
- [x] 3.5 组装 Dashboard 页面

## 4. 组件安装器（component-installer）

- [x] 4.1 创建 StarRocks 配置表单组件
- [x] 4.2 实现表单验证逻辑
- [x] 4.3 创建 SSE 进度条组件（ProgressBar）
- [x] 4.4 实现 SSE 连接管理（EventSource + 自动重连）
- [x] 4.5 组装 Installer 页面

## 5. 构建与部署

- [x] 5.1 配置前端 Dockerfile（Nginx 多阶段构建）
- [ ] 5.2 更新 docker-compose.yml（后端 + 前端）
- [ ] 5.3 验证全链路（前端 → 后端 API → K8s 集群）
