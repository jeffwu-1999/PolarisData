## 1. 项目初始化与依赖管理

- [x] 1.1 初始化 Go module（`go mod init polarisdata`）
- [x] 1.2 添加依赖：`k8s.io/client-go`、`sigs.k8s.io/controller-runtime`、`sigs.k8s.io/yaml`

## 2. 组件插件接口与注册管理器

- [x] 2.1 定义 `Component` 接口（`pkg/plugin/component.go`）：Name、GetResourceDefs、Install、Upgrade、GetStatus、Scale、Uninstall
- [x] 2.2 定义 `ResourceDef`、`ComponentStatus`、`UpgradeOptions`、`ReadyCheckConfig` 等支撑结构体
- [x] 2.3 实现 `Registry` 管理器（`pkg/plugin/registry.go`）：Register、MustRegister、Get、List

## 3. 通用 YAML 资源加载器

- [x] 3.1 实现多文档 YAML 解析器（`pkg/resource/loader.go`）：支持 `---` 分隔、返回 `[]unstructured.Unstructured`
- [x] 3.2 实现目录递归扫描加载（`.yaml` / `.yml`）
- [x] 3.3 实现 Go `text/template` 变量渲染（支持 Values 结构体注入）

## 4. 幂等资源 Apply 引擎

- [x] 4.1 实现 K8s dynamic client 封装（`pkg/resource/client.go`）：Get、Create、Patch 操作
- [x] 4.2 实现拓扑排序（`pkg/resource/sort.go`）：基于 DependsOn 排序 + 循环依赖检测
- [x] 4.3 实现 Apply 引擎主逻辑（`pkg/resource/apply.go`）：先检查 → Create/Patch，支持 dry-run
- [x] 4.4 实现资源就绪检查器（`pkg/resource/health.go`）：轮询 Status.conditions/phase，超时控制

## 5. StarRocks 资源清单

- [x] 5.1 创建 `manifests/starrocks/crd/starrocks.com_starrocks.yaml`（StarRocksCluster CRD）
- [x] 5.2 创建 `manifests/starrocks/operator/` 下的 namespace、SA、ClusterRole、Deployment YAML
- [x] 5.3 创建 `manifests/starrocks/instance/starrocks-cluster.yaml`（StarRocksCluster CR 实例）

## 6. StarRocks Manager 实现

- [x] 6.1 实现 `StarRocksManager` 结构体与初始化函数（`internal/starrocks/manager.go`）
- [x] 6.2 实现 `GetResourceDefs()`：返回 manifests/starrocks/ 下资源的 ResourceDef 列表
- [x] 6.3 实现 `Install()`：调用 Apply 引擎按序 Apply 所有资源
- [x] 6.4 实现 `GetStatus()`：查询 StarRocksCluster CR 的 Status 并映射为 ComponentStatus
- [x] 6.5 实现 `Scale()`：Patch StarRocksCluster CR 的副本数字段
- [x] 6.6 实现 `Uninstall()`：先删 Instance → 再删 Operator 资源（保留 CRD）
- [x] 6.7 实现 `Upgrade()`：重新 Apply 资源，利用 server-side apply 实现更新

## 7. 集成验证

- [x] 7.1 编写 main.go 入口：初始化 Registry、注册 StarRocksManager、执行 Install
- [ ] 7.2 验证 StarRocks 完整安装流程（CRD → Operator → Instance 顺序正确）
- [ ] 7.3 验证幂等性：重复 Install 不报错
- [ ] 7.4 验证 GetStatus 返回正确的组件状态
- [ ] 7.5 验证 Scale 和 Uninstall 操作
