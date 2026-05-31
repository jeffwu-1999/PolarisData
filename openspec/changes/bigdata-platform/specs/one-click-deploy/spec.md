## ADDED Requirements

### Requirement: Component selection and deployment initiation
平台 SHALL 提供组件选择界面，用户可选择要部署的组件（HDFS、Spark、Flink、StarRocks）及其版本，并一键发起部署流程。

#### Scenario: Select components and start deployment
- **WHEN** 用户在部署页面选择组件组合（如 HDFS + Spark + StarRocks）并选择版本后点击"一键部署"
- **THEN** 系统启动部署流程，显示部署进度状态，按依赖顺序依次部署各组件

#### Scenario: Version compatibility check
- **WHEN** 用户选择的组件版本组合不在兼容矩阵中
- **THEN** 系统提示版本不兼容警告，阻止部署启动

### Requirement: Deployment mode selection
平台 SHALL 支持物理机（Ansible）和 Kubernetes（Helm）两种部署模式，用户在部署前 MUST 选择部署模式。

#### Scenario: Physical machine deployment mode
- **WHEN** 用户选择"物理机部署"模式并配置目标节点信息
- **THEN** 系统使用 Ansible Playbook 在目标节点上执行组件部署

#### Scenario: Kubernetes deployment mode
- **WHEN** 用户选择"Kubernetes部署"模式并配置 K8s 集群连接信息
- **THEN** 系统使用 Helm Chart 在 K8s 集群中部署组件

### Requirement: Deployment progress tracking
平台 SHALL 实时展示部署进度，包括每个组件的当前状态（待部署/部署中/已完成/失败）和详细日志。

#### Scenario: View deployment progress
- **WHEN** 部署流程正在执行
- **THEN** 用户可查看每个组件的部署状态和实时日志输出

#### Scenario: Deployment failure handling
- **WHEN** 某组件部署失败
- **THEN** 系统标记该组件为失败状态，暂停后续依赖组件的部署，并提供失败原因与排查建议

### Requirement: Dependency orchestration
平台 SHALL 自动处理组件间的依赖关系，按正确顺序部署组件（如 HDFS 须先于 Spark 和 Flink 部署）。

#### Scenario: Automatic dependency ordering
- **WHEN** 用户选择部署包含 HDFS 和 Spark 的组合
- **THEN** 系统自动先部署 HDFS，待 HDFS 就绪后再部署 Spark

### Requirement: Cluster initialization
部署完成后，平台 SHALL 自动完成集群初始化，包括基础配置推送、组件健康检查与集群状态确认。

#### Scenario: Post-deployment cluster initialization
- **WHEN** 所有选定组件部署成功完成
- **THEN** 系统自动执行集群初始化流程（配置推送、启动服务、健康检查），确认集群状态为"就绪"