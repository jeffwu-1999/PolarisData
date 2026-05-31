## ADDED Requirements

### Requirement: Component health status monitoring
平台 SHALL 实时展示每个大数据组件（HDFS、Spark、Flink、StarRocks）的健康状态（健康/告警/异常/未知）。

#### Scenario: View component health overview
- **WHEN** 用户打开监控页面
- **THEN** 系统展示所有组件的当前健康状态，使用颜色标识（绿色健康、黄色告警、红色异常）

#### Scenario: Component status transitions
- **WHEN** 某组件从健康状态变为异常状态
- **THEN** 系统实时更新状态标识并触发告警通知

### Requirement: Component-specific metrics collection
平台 SHALL 采集各组件的关键性能指标：
- HDFS: NameNode 内存使用、DataNode 存储容量、块数、副本状态
- Spark: 应用数、任务数、 executor 数、资源利用率
- Flink: Job 数、TaskManager 数、背压指标、Checkpoint 耗时
- StarRocks: FE/BE 状态、查询 QPS、导入 QPS、存储使用率

#### Scenario: View HDFS metrics
- **WHEN** 用户选择查看 HDFS 组件指标
- **THEN** 系统展示 NameNode 内存、DataNode 存储使用率、块完整性等关键指标

#### Scenario: View Flink backpressure metrics
- **WHEN** 用户选择查看 Flink 背压指标
- **THEN** 系统展示各 Job 的背压比例与趋势图

### Requirement: Component metrics dashboard
平台 SHALL 为每个组件提供预置的 Grafana 仪表盘模板，用户可一键查看组件指标可视化图表。

#### Scenario: Open component dashboard
- **WHEN** 用户点击某组件的"查看仪表盘"按钮
- **THEN** 系统打开该组件的 Grafana 仪表盘，展示预配置的指标图表

### Requirement: Component service process monitoring
平台 SHALL 展示每个组件的各服务进程（Master/Worker/NameNode/DataNode 等）的运行状态与进程信息。

#### Scenario: View HDFS service processes
- **WHEN** 用户查看 HDFS 的服务进程列表
- **THEN** 系统展示 NameNode、DataNode、JournalNode 等进程的运行状态、所在节点、启动时间