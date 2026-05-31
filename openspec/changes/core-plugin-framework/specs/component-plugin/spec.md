## ADDED Requirements

### Requirement: Component interface definition
The system SHALL define a `Component` interface in `pkg/plugin/component.go` that all component plugins MUST implement.

The interface SHALL include the following methods:
- `Name() string` — 返回组件唯一标识名称
- `GetResourceDefs() []ResourceDef` — 返回组件所需的资源清单列表（含依赖信息）
- `Install(ctx context.Context) error` — 执行组件安装（Apply 所有资源）
- `Upgrade(ctx context.Context, opts UpgradeOptions) error` — 执行组件升级
- `GetStatus(ctx context.Context) (*ComponentStatus, error)` — 查询组件健康状态
- `Scale(ctx context.Context, replicas int32) error` — 扩缩容
- `Uninstall(ctx context.Context) error` — 卸载组件

#### Scenario: Install successfully
- **WHEN** 调用 Component.Install()
- **THEN** 系统调用 ResourceDefs 中的资源按照依赖顺序 Apply 到 K8s 集群

#### Scenario: GetStatus returns component health
- **WHEN** 调用 Component.GetStatus()
- **THEN** 返回 ComponentStatus 包含 Phase(Installing/Running/Failed/Unknown)、各资源状态列表、以及错误信息

#### Scenario: Scale modifies instance replicas
- **WHEN** 调用 Component.Scale(replicas)
- **THEN** 系统找到该组件的 Instance 资源定义，更新其副本数为指定值

### Requirement: Registry manager
The system SHALL provide a `Registry` in `pkg/plugin/registry.go` for managing component plugins.

The Registry SHALL support:
- `Register(comp Component) error` — 注册一个组件（名称重复则报错）
- `Get(name string) (Component, bool)` — 按名称查找组件
- `List() []Component` — 列出所有已注册组件
- `MustRegister(comp Component)` — 注册组件，重复时 panic

#### Scenario: Register new component
- **WHEN** 调用 Registry.Register(comp)
- **THEN** 组件被加入内部 map，可通过 Get() 和 List() 检索

#### Scenario: Register duplicate name fails
- **WHEN** 调用 Registry.Register(comp1) 再 Register(comp2)，且 comp1.Name() == comp2.Name()
- **THEN** 第二次注册返回 error，提示组件名称已存在

### Requirement: ResourceDef structure
The system SHALL define a `ResourceDef` struct to describe a single resource to be managed.

ResourceDef SHALL contain:
- `Name string` — 资源标识名（用于日志和依赖引用）
- `FilePath string` — YAML 文件路径（相对于 manifests/ 目录）
- `DependsOn []string` — 依赖的其他 ResourceDef.Name 列表
- `ReadyCheck *ReadyCheckConfig` — 可选的就绪检查配置

#### Scenario: ResourceDef with dependencies
- **WHEN** ResourceDef A 的 DependsOn 包含 ["B", "C"]
- **THEN** Apply 引擎保证 B 和 C 先于 A 被 Apply
