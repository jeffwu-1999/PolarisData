## Why

Phase 1 搭建了后端骨架和 CLI 点火工具，但 WebUI 管理中心仍为空目录。用户需要通过图形化界面查看集群状态、安装组件、配置参数，而非仅依赖命令行和 API。

## What Changes

- 在 `web/` 目录搭建 Vue 3 + TailwindCSS 前端骨架
- 实现集群状态仪表盘页面（健康度、资源用量、StorageClass 列表）
- 实现 StarRocks 一键部署表单页面
- 实现 SSE 安装进度实时展示组件
- 配置 Vite 开发服务器与后端 API 代理
- 编写 Dockerfile 多阶段构建前端产物

## Capabilities

### New Capabilities
- `cluster-dashboard`: 集群概览页，展示健康状态、CPU/内存资源、StorageClass 列表
- `component-installer`: 组件安装页面，包含 StarRocks 配置表单和实时安装进度展示
- `frontend-shell`: 前端基础骨架，包含路由、布局、API 客户端封装

### Modified Capabilities

- (无)

## Impact

- 新增 `web/` 目录，包含完整的 Vue 3 项目
- 后端无需修改现有 API，前端直接对接 `/api/v1/*`
- 新增 `deploy/manifests/ingress.yaml`（可选），用于生产环境域名暴露
- 新增 `docker-compose.yml` 或前端 dev 代理配置
