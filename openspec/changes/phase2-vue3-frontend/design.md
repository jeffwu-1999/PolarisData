## Context

Phase 1 已完成后端骨架（Gin + client-go），提供 `/api/v1/health`、`/api/v1/resources`、`/api/v1/storage-classes`、`/api/v1/install/stream`（SSE）、`/api/v1/deploy/starrocks` 五个端点。`web/` 目录为空，需搭建前端骨架对接这些 API。

## Goals / Non-Goals

**Goals:**
- Vue 3 + TypeScript + TailwindCSS 前端项目，使用 Vite 构建
- 集群状态仪表盘（健康度、资源、StorageClass）
- StarRocks 一键部署表单
- SSE 实时安装进度展示
- API 客户端封装（axios）
- Docker 多阶段构建

**Non-Goals:**
- HDFS/Spark/Flink 安装页面（Phase 2 后续）
- 用户认证/登录
- WebSocket 替代 SSE
- Helm Chart 打包

## Decisions

- **Vue 3 Composition API + `<script setup>`**: 符合 Vue 3 最佳实践，类型安全
- **TailwindCSS + Headless UI**: 轻量级 UI 方案，无组件库依赖，便于定制
- **Pinia 状态管理**: Vue 3 官方推荐，比 Vuex 更轻量
- **Vue Router**: 官方路由方案，支持懒加载
- **Axios + SSE 原生 API**: SSE 直接使用 `EventSource`，REST 请求使用 Axios
- **Vite Proxy**: 开发环境代理 `/api` 到后端 :8080
- **`web/` 作为独立项目**: 不与 Go 后端耦合，可独立开发构建

## Risks / Trade-offs

- **SSE 浏览器兼容性**: EventSource 不支持自定义请求头，无需认证的场景下可行。如果需要 Token 认证，需降级为 fetch + ReadableStream
- **前后端分离导致 CORS**: 生产环境中建议使用 Ingress 或 Nginx 统一暴露，避免跨域问题
