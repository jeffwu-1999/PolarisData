## Context

PolarisData 是一站式大数据运维管理平台，当前引导流程（Bootstrap Wizard）采用 4 步设计：Connect → Configure → Deploy → Handover。Connect 步骤仅支持粘贴 kubeconfig 文本连接远端 K8s 集群。集群的 `DeployMode` 字段默认为 `ansible`，但实际部署引擎只实现了 K8s Apply Engine（`DeployEngine.Deploy` 通过 `plugin.Registry` 调用各组件的 `Install` 方法，底层使用 `resource.ApplyEngine` 做 Server-Side Apply）。Ansible 部署路径虽已有完整 playbook（`deploy/ansible/` 目录下 4 组角色），但未被一键部署流程调用。

前端 `BootstrapContext` 维持 `kubeconfig` 字符串作为唯一连接凭证，`ConnectPage.jsx` 仅提供 TextArea 粘贴 kubeconfig。`ClusterCreateRequest` 中 `kube_config` 和 `deploy_mode` 两个字段已存在但未充分利用。

## Goals / Non-Goals

**Goals:**

- 平台作为 K8s 的第一个引导程序：用户打开 PolarisData 即可发现和管理本地 K8s 集群
- 引导 Connect 步骤支持三种模式：本地集群自动发现、手动输入集群（kubeconfig/地址+凭证）、手动输入主机列表（裸金属部署）
- 一键部署根据选择的部署目标路由到 K8s Apply Engine 或 Ansible Engine
- 集群管理页面直观区分集群来源（local/remote/manual）

**Non-Goals:**

- 不实现云厂商 K8s API 发现（EKS/GKE/AKS）
- 不实现 K8s 集群本身的安装（如 k3s/kind 安装器）
- 不修改 Ansible playbook 的目录结构和角色定义
- 不引入 client-go 依赖（继续使用现有 REST 客户端）

## Decisions

### 1. 本地 K8s 发现策略：文件探测 + 进程检测

**选择**：读取默认 kubeconfig 路径（`~/.kube/config`），检测本地 K8s 进程（`kubectl`、`minikube`、`kind`），尝试用默认 kubeconfig 做 connectivity check。

**替代方案**：
- 仅读取 kubeconfig 文件 → 无法区分本地 vs 远端集群
- 使用 `kubectl config current-context` 命令 → 依赖 kubectl 安装，但大部分本地 K8s 用户确实有 kubectl

**理由**：文件探测是最可靠的方式（所有 K8s 工具都会写入 kubeconfig），进程检测作为辅助信息帮助用户确认本地环境状态。connectivity check 能直接验证集群是否可达和权限是否足够。

### 2. 部署目标路由：基于 Cluster.DeployMode 字段

**选择**：利用现有 `Cluster.DeployMode` 字段（当前默认 `ansible`），扩展为三种值：`k8s-local`、`k8s-remote`、`ansible`。`DeployEngine.Deploy` 根据 `DeployMode` 路由到不同执行路径。

**替代方案**：
- 新增 `DeployTarget` 独立字段 → 与现有 `DeployMode` 语义重叠
- 在前端硬编码路由 → 后端无法独立决策

**理由**：`DeployMode` 已存在于 Cluster 模型和 `ClusterCreateRequest` 中，语义正好匹配。将其值域扩展为三值比新增字段更简洁。`k8s-local` 和 `k8s-remote` 在后端执行逻辑上相同（都走 ApplyEngine），但前端展示和连接方式不同。

### 3. Ansible Engine 调用方式：Go 进程内 subprocess

**选择**：新增 `AnsibleEngine` 服务，通过 `os/exec` 调用 `ansible-playbook` 命令，传入 inventory 和变量参数。

**替代方案**：
- 使用 Ansible Go library（不存在成熟方案）
- 通过 SSH 直接执行脚本 → 丧失 Ansible 的幂等性和角色管理
- 前置要求 Ansible Runner REST API → 需额外部署服务

**理由**：Ansible playbook 已定义完善，`os/exec` 调用是最直接、最可维护的方式。大数据运维场景中 Ansible 是标准工具，运维人员机器上通常已安装。执行输出通过 stdout/stderr 捕获后写入 DeployTask.LogOutput。

### 4. 前端引导流程重构：模式选择 Radio → 条件分支表单

**选择**：ConnectPage 顶部增加 `Radio.Group` 选择连接模式（本地发现 / 手动集群 / 手动主机），根据选择渲染不同表单区域。本地发现模式自动调用 discovery API 并填充结果，无需用户手动粘贴。

**理由**：单页三种模式比拆成多个路由更流畅，Radio.Group 交互最直观。本地发现模式下应尽量自动填充，减少用户操作。

### 5. Cluster 模型扩展：Source 字段

**选择**：新增 `Source` 字段（值域：`local` / `remote` / `manual`），标记集群来源。`DeployMode` 继续控制部署引擎选择。

**替代方案**：
- 仅用 `DeployMode` 推断来源 → `k8s-local` 可推知 `local`，但 `k8s-remote` 和 `ansible` 的来源不明确
- 不区分来源 → 集群列表无法直观标识

**理由**：Source 和 DeployMode 语义不同。Source 表示"从哪里发现的"，DeployMode 表示"用什么方式部署"。分开管理更灵活。

## Risks / Trade-offs

- **[本地 kubeconfig 可能不存在]** → 当检测失败时，自动切换到手动输入模式，并提示用户手动粘贴或安装 K8s 工具
- **[本地 K8s 权限可能不足]** → discovery API 返回权限检查结果，不够时提示用户配置 RBAC 或切换到手动模式
- **[Ansible 可能未安装]** → Ansible Engine 在调用前检测 `ansible-playbook` 命令可用性，不可用时返回明确错误提示
- **[Windows 环境本地 K8s 检测]** → Windows 上 kubeconfig 路径为 `%USERPROFILE%\.kube\config`，进程检测命令不同（`where` vs `which`），需要跨平台处理
- **[subprocess 调用安全性]** → Ansible inventory 文件由系统生成在临时目录，执行后清理，避免路径注入