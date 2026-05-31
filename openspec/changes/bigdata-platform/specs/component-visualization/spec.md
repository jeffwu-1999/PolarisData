## ADDED Requirements

### Requirement: Component Web UI unified entry
平台 SHALL 提供各组件原生 Web UI 的统一入口列表，用户可通过平台直接访问各组件管理界面。

#### Scenario: Access HDFS NameNode Web UI
- **WHEN** 用户点击 HDFS 的"管理界面"入口
- **THEN** 系统在新页面中打开 HDFS NameNode Web UI

#### Scenario: Access Spark History Server UI
- **WHEN** 用户点击 Spark 的"管理界面"入口
- **THEN** 系统打开 Spark History Server Web UI

#### Scenario: Access Flink Web Dashboard
- **WHEN** 用户点击 Flink 的"管理界面"入口
- **THEN** 系统打开 Flink JobManager Web Dashboard

#### Scenario: Access StarRocks Dashboard
- **WHEN** 用户点击 StarRocks 的"管理界面"入口
- **THEN** 系统打开 StarRocks FE Web UI

### Requirement: Embedded component visualization
平台 SHALL 支持将组件关键可视化内容（如 HDFS 存储分布图、Spark 任务列表、Flink Job 运行图）嵌入平台页面内展示。

#### Scenario: Embedded HDFS storage visualization
- **WHEN** 用户进入 HDFS 可视化详情页
- **THEN** 系统在平台页面内展示 HDFS 存储使用分布图、文件数统计、DataNode 状态图

#### Scenario: Embedded Flink job topology
- **WHEN** 用户进入 Flink 可视化详情页
- **THEN** 系统在平台页面内展示 Flink Job 执行拓扑图与运行状态

### Requirement: Component operation shortcuts
平台 SHALL 在组件可视化页面提供常用操作快捷入口（如提交 Spark 作业、创建 Flink Job、执行 StarRocks SQL）。

#### Scenario: Submit Spark job shortcut
- **WHEN** 用户在 Spark 可视化页面点击"提交作业"
- **THEN** 系统打开作业提交表单，支持配置作业参数并提交到 Spark 集群

#### Scenario: Execute StarRocks SQL shortcut
- **WHEN** 用户在 StarRocks 可视化页面点击"SQL查询"
- **THEN** 系统打开 SQL 执行窗口，支持编写并执行 SQL 语句