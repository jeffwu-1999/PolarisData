## ADDED Requirements

### Requirement: Cluster resource overview
平台 SHALL 提供集群整体资源概览，包括总 CPU、内存、磁盘、网络的分配与使用情况。

#### Scenario: View cluster resource overview
- **WHEN** 用户打开资源监控页面
- **THEN** 系统展示集群资源总量、已分配量、剩余可用量及使用率百分比

### Requirement: Node-level resource monitoring
平台 SHALL 展示每个节点的 CPU、内存、磁盘、网络资源的实时使用情况与历史趋势。

#### Scenario: View node resource details
- **WHEN** 用户选择某节点查看资源详情
- **THEN** 系统展示该节点 CPU 使用率、内存使用率、磁盘使用率、网络吞吐量的实时值与趋势曲线

#### Scenario: Identify resource bottleneck
- **WHEN** 某节点资源使用率超过阈值（如 CPU > 90%）
- **THEN** 系统在节点列表中标记该节点为资源紧张状态

### Requirement: Resource historical trends
平台 SHALL 提供集群与节点资源的历史趋势查询，支持时间范围选择（1h/6h/24h/7d/30d）。

#### Scenario: View 7-day resource trend
- **WHEN** 用户选择时间范围为"7天"
- **THEN** 系统展示过去7天的集群 CPU、内存、磁盘使用率趋势曲线图

### Requirement: Resource usage by component
平台 SHALL 展示各大数据组件的资源占用情况，便于了解哪个组件消耗了多少集群资源。

#### Scenario: View component resource allocation
- **WHEN** 用户查看组件资源占用视图
- **THEN** 系统展示每个组件占用的 CPU、内存、磁盘资源量与占比