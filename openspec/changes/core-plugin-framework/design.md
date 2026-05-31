## Context

polarisdata 当前处于骨架阶段，尚无任何组件接入能力。为了支撑 StarRocks、Flink、Spark、HDFS 等大数据组件的一键部署与全生命周期管理，核心框架必须先解决以下问题：

1. 组件逻辑如何在核心框架中保持统一抽象
2. 资源清单（YAML）如何加载、渲染并安全地 Apply 到 K8s
3. CRD → Operator → Instance 的资源创建顺序如何保证

本设计围绕“插件架构 + 通用资源引擎”的思路，先搭建基座，再以 StarRocks 验证可行性。

## Goals / Non-Goals

**Goals:**
- 定义 `Component` 接口，覆盖安装、升级、状态查询、扩缩容、卸载等完整生命周期
- 实现 `Registry`，支持按名称动态查找和遍历所有已注册组件
- 实现通用的 YAML 资源加载器，支持多文档 YAML、Go template 变量渲染、目录递归加载
- 实现幂等的 Apply 引擎，对所有资源执行“先 Get/List → 决定 Create/Update/Patch”策略
- 自动推导资源之间的拓扑依赖顺序（CRD → Operator → Instance），确保按序 Apply
- 以 StarRocks 组件为例编写 Manager，完整走通框架流程

**Non-Goals:**
- 不涉及组件内部的详细健康检查和自愈逻辑（由 Operator 自身保证）
- 不实现 Web UI 或 API Server（那是后续阶段）
- 不处理多集群场景（单 kubeconfig 连接一个集群）
- 不涉及组件配置的热更新热加载（配置变更走 Upgrade 接口重新 Apply）

## Decisions

### Decision 1: 插件接口放在 `pkg/plugin/` 而非 `pkg/component/`
**选择**：`pkg/plugin/` 作为接口定义和注册管理包。
**理由**：`plugin` 一词更准确表达“可插拔”语义，与 Go 的 Plugin 模式（`plugin` package）解耦更清晰。
**备选**：`pkg/core/` — 不够具体，与核心框架职责混在一起。

### Decision 2: 使用 `interface{}` 泛型代替 `interface{}` 裸传
**选择**：Component 接口返回值统一使用 `*v1.StatusResult` 结构体，而非 `interface{}`。
**理由**：明确的返回值契约，调用方无需做类型断言，序列化/日志更友好。

### Decision 3: 资源 Apply 选用 Patch（server-side apply）而非 Update
**选择**：优先使用 `PATCH`（server-side apply with `fieldManager`），仅在资源不存在时 `Create`。
**理由**：Server-side apply 能更好地处理字段所有权冲突，适合多组件管理同一资源的场景。
**备选**：`Update`（全量覆盖）— 容易丢失其他管理者设置的字段。

### Decision 4: 资源排序采用静态拓扑配置而非运行时图分析
**选择**：通过 `ResourceDef` 中的 `DependsOn []string` 字段显式声明依赖，由 Apply 引擎做拓扑排序。
**理由**：组件开发者最清楚自己资源的依赖关系，运行时自动推导不可靠且复杂。
**备选**：基于 CRD → Operator → Instance 的命名规则自动推导 — 不够灵活，无法处理 Operator 内多个 CRD 的细粒度依赖。

### Decision 5: YAML 模板渲染使用标准 `text/template`
**选择**：使用 Go 标准库 `text/template`，注入 `Values` 结构体。
**理由**：零依赖，足够满足当前变量替换需求（如 namespace、image tag、replicas）。
**备选**：Helm chart 模式 — 太重，polarisdata 不需要完整的 chart 打包发布能力。

### Decision 6: 组件目录结构规范
**选择**：
```
manifests/{component}/
├── crd/          # CRD YAML 清单
├── operator/     # Operator Deployment/ServiceAccount 等
└── instance/     # 组件实例 CR（Custom Resource）
```
**理由**：按照 K8s 资源的“定义→运行→实例”三层语义组织，便于 Apply 引擎按目录顺序加载。

## Risks / Trade-offs

| 风险 | 缓解措施 |
|------|----------|
| 不同组件 CRD 冲突 | Apply 引擎先检查 CRD 是否已存在，存在则跳过创建 |
| Operator 版本与 CRD 版本不兼容 | 要求 Component 实现者保证 `GetResourceDefs()` 返回的版本匹配，框架不做校验 |
| 资源 Apply 超时（大 CRD yaml） | 设置默认 60s 超时，超时后返回错误并回滚（回滚仅记录，不自动删除已创建资源） |
| 模板渲染变量缺失导致 Apply 失败 | 渲染前置校验：`text/template` 未定义变量会直接报错，由框架捕获并给出友好提示 |

## Open Questions

- Server-side apply 的 `fieldManager` 名称是否需要包含组件名称以区分？当前方案：使用 `polarisdata-{component_name}` 格式。
- 是否需要支持 resources 的自定义排序函数（除 DependsOn 外）以应对特殊场景？当前先不支持，视后续需求添加。
