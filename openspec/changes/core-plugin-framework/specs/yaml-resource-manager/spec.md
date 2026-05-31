## ADDED Requirements

### Requirement: Multi-document YAML loader
The system SHALL provide a YAML loader in `pkg/resource/loader.go` that can:
- 读取单个 YAML 文件（支持 `---` 分隔的多文档）
- 递归读取一个目录下的所有 `.yaml` / `.yml` 文件
- 返回 `[]unstructured.Unstructured` 或按文件名分组的资源列表

#### Scenario: Load single multi-doc YAML
- **WHEN** 加载包含 3 个文档（`---` 分隔）的 YAML 文件
- **THEN** 返回包含 3 个 Unstructured 对象的切片

#### Scenario: Load directory recursively
- **WHEN** 加载 manifests/starrocks/ 目录
- **THEN** 返回该目录下所有 .yaml / .yml 文件被解析后的全部资源

### Requirement: Template variable rendering
The system SHALL support Go `text/template` variable rendering in YAML files before parsing.

模板数据 SHALL 通过 `Values` 结构体注入，包含至少以下字段：
- `Namespace string`
- `Version string`
- `Replicas int32`
- `Extra map[string]interface{}` — 组件自定义变量

#### Scenario: Render template before apply
- **WHEN** YAML 中包含 `{{ .Values.Namespace }}`
- **THEN** 渲染后该占位符被替换为实际的 namespace 值

### Requirement: Idempotent resource Apply engine
The system SHALL implement an Apply engine in `pkg/resource/apply.go` with the following behavior：

对每个资源：
1. 先尝试 Get（通过 GVR + namespace + name）
2. 若资源不存在 → Create
3. 若资源已存在 → Patch（server-side apply）
4. 支持 `--dry-run` 模式（只验证不实际写入）

Apply 引擎 SHALL 使用 `k8s.io/client-go` 的 dynamic client 或 `controller-runtime` 的 client。

#### Scenario: Resource does not exist
- **WHEN** Apply 引擎尝试 Apply 一个不存在的资源
- **THEN** 引擎调用 Create 创建该资源

#### Scenario: Resource already exists
- **WHEN** Apply 引擎尝试 Apply 一个已存在的资源
- **THEN** 引擎调用 Patch（server-side apply）更新该资源

#### Scenario: Dry-run mode
- **WHEN** Apply 引擎以 dry-run=true 模式执行
- **THEN** 引擎执行所有检查但跳过 Create/Patch 操作

### Requirement: Dependency-based resource ordering
The system SHALL support topological sorting of resources based on `DependsOn` field in `ResourceDef`.

排序规则：
- 无依赖的资源排在最前面
- 有依赖的资源排在依赖项之后
- 检测循环依赖并报错

排序结果 SHALL 被 Apply 引擎用来决定 Apply 顺序。

#### Scenario: Topological sort with dependencies
- **WHEN** 资源 A 依赖 B，资源 B 依赖 C
- **THEN** 排序结果为 [C, B, A]

#### Scenario: Circular dependency detected
- **WHEN** 资源 A 依赖 B，B 依赖 A
- **THEN** 排序返回错误，提示存在循环依赖

### Requirement: Ready check after apply
The system SHALL support optional readiness checks after applying a resource（基于 K8s Status 字段）。

Ready check 配置包含：
- `Timeout time.Duration` — 最大等待时间
- `Interval time.Duration` — 轮询间隔
- 检查逻辑：读取资源的 `.status.conditions` 或 `.status.phase` 字段

#### Scenario: Resource becomes ready
- **WHEN** Apply 后等待资源 Ready，且资源在超时前变为 Ready
- **THEN** 返回 nil 表示就绪

#### Scenario: Resource timeout waiting for ready
- **WHEN** Apply 后等待资源 Ready，但超时仍未 Ready
- **THEN** 返回超时错误，但 Apply 本身成功
