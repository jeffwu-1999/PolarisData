## Why

当前 PolarisData 平台的引导流程仅支持粘贴 kubeconfig 文本连接远端 K8s 集群，无法识别和管理本地 K8s 集群，也无法在"集群管理+一键部署"环节提供本地集群与手动输入两种部署模式的选择。作为大数据基础设施的第一个引导程序，平台需要具备发现本地 K8s 集群、自动配置连接、并让用户在一键部署时灵活选择部署目标（本地集群 / 手动指定集群 / 手动输入主机信息）的能力。

## What Changes

- 新增本地 K8s 集群自动发现与连接功能：检测本地 kubeconfig 默认路径（`~/.kube/config`）、检测本地 K8s 节点（kubectl、minikube、kind 等），自动填充连接信息
- 重构引导流程（Bootstrap Wizard）Connect 步骤：从单一"粘贴 kubeconfig"改为三种连接模式——本地集群自动发现、手动输入集群地址+凭证、手动输入主机列表（Ansible 裸金属部署）
- 一键部署增加部署目标选择：部署前明确选择将组件部署到"本地 K8s 集群"或"手动指定的目标"，并根据选择路由到不同的部署引擎（K8s Apply Engine vs Ansible Engine）
- 集群管理页面增强：支持本地集群标记、集群来源标识（local/remote/manual），在集群列表中直观区分集群类型
- 后端新增本地 K8s 检测 API：自动扫描本地环境，返回发现的集群信息

## Capabilities

### New Capabilities
- `local-k8s-discovery`: 本地 K8s 集群自动发现与连接配置，检测本地 kubeconfig、minikube/kind 状态，返回集群连接信息
- `deploy-target-selector`: 一键部署时的部署目标选择机制，支持本地 K8s 集群、手动输入集群、手动输入主机三种模式，路由到不同部署引擎
- `manual-host-input`: 手动输入主机信息的部署模式，支持裸金属/Ansible 部署场景，收集主机列表与 SSH 凭证

### Modified Capabilities

## Impact

- **前端**：`pages/bootstrap/` 引导流程重构，`pages/cluster/` 集群管理页面增强，`pages/deploy/` 部署页面增加目标选择
- **后端**：`internal/bootstrap/` 增加 K8s 本地检测逻辑，`internal/deploy/` 增加部署目标路由，`internal/cluster/` 增加集群来源标识
- **API**：新增 `/api/v1/bootstrap/local-discovery` 接口，修改 `/api/v1/bootstrap/connect` 支持三种模式，修改 `/api/v1/deploy` 支持部署目标参数
- **部署引擎**：Ansible 部署流程需要从手动触发改为可被一键部署路由调用
- **数据库模型**：Cluster 模型增加 `source` 字段（local/remote/manual），Node 模型增加 `connection_type`