## Why

polarisdata 需要一个通用的插件化框架，将大数据组件的部署与运维逻辑从核心框架中解耦。当前项目只有基础骨架，缺少标准的组件接口定义、插件注册机制以及统一的资源管理能力。若不先建立框架，后续每个组件的接入都会重复造轮子，且无法保证一致的状态管理行为。

## What Changes

- 定义 `Component` 接口，包含 `Install()`, `Upgrade()`, `GetStatus()`, `Scale()`, `Uninstall()`, `GetResourceDefs()` 等方法
- 实现 `Registry` 管理器，支持组件的动态注册与按名称查找
- 编写通用的 YAML 资源加载器（支持多文档 YAML、变量渲染、目录递归扫描）
- 实现幂等的资源 Apply 引擎（先 Get/List 检查，再 Create/Update/Patch），自动处理 CRD → Operator → Instance 的依赖顺序
- 以 StarRocks 为例，编写一个完整的 Manager 实现，验证框架可行性
- 建立 `manifests/` 目录规范，存放各组件的 YAML 资源清单

## Capabilities

### New Capabilities
- `component-plugin`: 定义 Component 接口与 Registry 管理器，作为所有组件的基座
- `yaml-resource-manager`: 通用的 YAML 加载、模板渲染、资源 Apply 引擎，处理资源依赖顺序
- `starrocks-deployment`: StarRocks 组件的完整 Manager 实现，作为参考实现验证框架

### Modified Capabilities

无（当前为全新项目，尚无已有 spec）。

## Impact

- 新增 `pkg/plugin/` 目录：Component 接口定义、Registry 实现
- 新增 `pkg/resource/` 目录：YAML 加载、Apply 引擎
- 新增 `internal/starrocks/` 目录：StarRocks Manager 实现
- 新增 `manifests/starrocks/` 目录：StarRocks 的 CRD、Operator、Instance YAML 清单
- 依赖新增：`k8s.io/client-go`、`sigs.k8s.io/controller-runtime`、`sigs.k8s.io/yaml`
