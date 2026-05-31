## ADDED Requirements

### Requirement: StarRocks Manager implements Component interface
The system SHALL provide a `StarRocksManager` in `internal/starrocks/manager.go` that implements the `Component` interface.

Manager 初始化时 SHALL 接收：
- `kubeconfig` 路径或 rest.Config
- Values 配置（namespace, version, replicas 等）

#### Scenario: Create StarRocksManager
- **WHEN** 使用有效的配置创建 StarRocksManager
- **THEN** 返回的实例满足 Component 接口，可被 Registry 注册

### Requirement: StarRocks component YAML manifests
The system SHALL provide StarRocks K8s resource manifests under `manifests/starrocks/` following the standard directory structure：

```
manifests/starrocks/
├── crd/
│   └── starrocks.com_starrocks.yaml     # StarRocks CRD
├── operator/
│   ├── namespace.yaml                   # 目标 namespace
│   ├── service-account.yaml             # Operator ServiceAccount
│   ├── cluster-role.yaml               # Operator ClusterRole + Binding
│   └── deployment.yaml                 # Operator Deployment
└── instance/
    └── starrocks-cluster.yaml           # StarRocksCluster CR 实例
```

#### Scenario: Manifests exist and are valid
- **WHEN** 检查 manifests/starrocks/ 目录
- **THEN** 所有必需文件存在且为合法 YAML

### Requirement: StarRocks Install workflow
When `StarRocksManager.Install()` is called, the system SHALL:

1. 加载 manifests/starrocks/ 目录下所有资源
2. 按 crd → operator → instance 目录顺序 Apply（但最终顺序由 DependsOn 决定）
3. 先 Apply CRD，等待 CRD 建立完成
4. 再 Apply Operator（namespace → sa → role → deployment）
5. 等待 Operator Deployment Ready
6. 最后 Apply Instance（StarRocksCluster CR）

#### Scenario: Full StarRocks installation
- **WHEN** 调用 StarRocksManager.Install()
- **THEN** CRD 先被注册，Operator 随后部署，Instance 最后创建
- **AND** 整个过程幂等，重复调用不会产生错误

### Requirement: StarRocks status query
`StarRocksManager.GetStatus()` SHALL query the StarRocksCluster CR's Status field and report:
- Phase（Running / Failed / Pending）
- StarRocks 各组件（FE / BE / CN）的副本数与 Ready 数
- 版本信息

#### Scenario: StarRocks cluster running
- **WHEN** StarRocksCluster.Status.Phase == "Running"
- **THEN** GetStatus() 返回 Phase: Running，包含 FE/BE/CN 副本数和 Ready 数

### Requirement: StarRocks scale
`StarRocksManager.Scale(replicas int32)` SHALL:
1. 找到 StarRocksCluster CR
2. 更新其 Spec 中各组件的副本数
3. Scale 操作通过 `Patch` 实现

#### Scenario: Scale StarRocks BE nodes
- **WHEN** 调用 Scale(5)
- **THEN** StarRocksCluster CR 的 BE 组件 replicas 被更新为 5

### Requirement: StarRocks uninstall
`StarRocksManager.Uninstall()` SHALL:
1. 删除 StarRocksCluster CR（Instance）
2. 等待 Instance 完全删除
3. 删除 Operator Deployment 及相关 RBAC
4. **不**删除 CRD（避免影响其他 CRD 实例）

#### Scenario: Uninstall StarRocks
- **WHEN** 调用 Uninstall()
- **THEN** Instance 和 Operator 被删除，CRD 保留
