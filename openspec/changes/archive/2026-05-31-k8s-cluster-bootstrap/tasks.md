## 1. 数据模型扩展

- [x] 1.1 Cluster 模型新增 `Source` 字段（值域：local/remote/manual，默认 remote），更新 `pkg/db/models.go` Cluster 结构体和 `AutoMigrate`
- [x] 1.2 ClusterCreateRequest 新增 `Source` 字段，更新 `internal/cluster/handler.go` Create 方法将 Source 写入 Cluster 记录
- [x] 1.3 ClusterUpdateRequest 新增 `Source` 字段，支持集群来源更新

## 2. 本地 K8s 发现 API

- [x] 2.1 新增 `internal/bootstrap/discovery.go`，实现 `LocalDiscovery` 函数：读取默认 kubeconfig 路径、解析内容、调用 `resource.CheckConnectivity`、检测本地 K8s 工具（kubectl/minikube/kind）
- [x] 2.2 在 `cmd/polaris-api/main.go` `registerBootstrapRoutes` 中新增 `/api/v1/bootstrap/local-discovery` GET 路由及 handler
- [x] 2.3 处理跨平台路径（Windows `%USERPROFILE%\.kube\config`，Linux/Mac `$HOME/.kube/config`）

## 3. SSH 连通性检查 API

- [x] 3.1 新增 `internal/bootstrap/ssh_check.go`，实现 SSH 连通性检查（使用系统默认 SSH 密钥或指定凭证），返回各主机 reachable 状态
- [x] 3.2 在 `registerBootstrapRoutes` 中新增 `/api/v1/bootstrap/ssh-check` POST 路由及 handler

## 4. Ansible Engine 实现

- [x] 4.1 新增 `internal/deploy/ansible_engine.go`，实现 `AnsibleEngine` 结构体：检测 `ansible-playbook` 可用性、生成 inventory 文件、调用 ansible-playbook、捕获 stdout/stderr、清理临时文件
- [x] 4.2 实现 inventory 生成逻辑：从数据库 Node 记录按 role 分组（master/worker/generic）生成 YAML inventory，写入临时目录
- [x] 4.3 实现 ansible-playbook subprocess 调用：传入 inventory 路径和 playbook 路径（`deploy/ansible/<component>/deploy.yml`），捕获输出写入 DeployTask.LogOutput
- [x] 4.4 修改 `DeployEngine.Deploy` 方法：根据 Cluster.DeployMode 字段路由到 ApplyEngine 或 AnsibleEngine
- [x] 4.5 实现组件依赖顺序的 Ansible 部署：按拓扑排序依次调用 ansible-playbook，更新 DeployTask 进度和状态

## 5. 引导流程 Connect 步骤重构（前端）

- [x] 5.1 重构 `web/src/context/BootstrapContext.jsx`：新增 `connectionMode`（local/manual-cluster/manual-hosts）和 `hostList` 状态字段，移除 `kubeconfig` 字符串单一依赖
- [x] 5.2 重构 `web/src/pages/bootstrap/ConnectPage.jsx`：顶部 Radio.Group 选择连接模式，根据模式渲染不同表单区域
- [x] 5.3 实现本地发现模式 UI：自动调用 `/api/v1/bootstrap/local-discovery`，显示发现结果（集群名、节点数、权限），自动填充连接信息
- [x] 5.4 实现手动集群模式 UI：保留现有 kubeconfig TextArea 粘贴功能，同时增加"手动输入集群地址+Token"选项
- [x] 5.5 实现手动主机模式 UI：动态添加主机行（hostname, IP, SSH user, SSH port, role dropdown），调用 `/api/v1/bootstrap/ssh-check` 验证连通性
- [x] 5.6 更新 `web/src/api/index.js`：新增 `bootstrapApi.localDiscovery()`、`bootstrapApi.sshCheck(hosts)` 方法

## 6. 配置和部署步骤适配（前端）

- [x] 6.1 修改 `web/src/pages/bootstrap/ConfigurePage.jsx`：根据 connectionMode 调整配置表单（K8s 模式显示 namespace/replicas，Ansible 模式显示主机角色分配）
- [x] 6.2 修改 `web/src/pages/bootstrap/DeployPage.jsx`：根据 deploy_mode 适配部署显示（K8s 模式保持现有 Steps+SSE 流，Ansible 模式显示 playbook 日志）
- [x] 6.3 修改 `web/src/pages/bootstrap/HandoverPage.jsx`：根据 connectionMode 调整交接说明（本地集群提示"服务已在集群中运行"，Ansible 模式提示"服务已部署到指定主机")

## 7. 集群管理页面增强（前端）

- [x] 7.1 修改集群列表页面：在每行集群显示 Source 标签（Local/Remote/Manual），使用不同颜色的 Ant Design Tag
- [x] 7.2 修改集群创建表单：支持选择连接模式并传入 Source 和 DeployMode 参数
- [x] 7.3 在集群详情页显示连接模式信息和来源标识

## 8. 集成测试和验证

- [x] 8.1 验证本地 K8s 发现 API 在无 kubeconfig 环境、有 kubeconfig 但集群不可达、正常可达三种场景的正确行为
- [x] 8.2 验证 DeployEngine 路由：k8s-local/k8s-remote 调用 ApplyEngine，ansible 调用 AnsibleEngine
- [x] 8.3 验证 Ansible Engine：inventory 生成、ansible-playbook 调用、输出捕获、临时文件清理
- [x] 8.4 验证前端引导流程三种模式的完整端到端流程