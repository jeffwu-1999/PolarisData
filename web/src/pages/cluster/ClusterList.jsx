import { useEffect, useState, useRef } from 'react';
import { Table, Button, Space, Modal, Form, Input, Select, Tag, message, Radio, Collapse, Card, Alert, Spin, Popconfirm } from 'antd';
import { clusterApi, bootstrapApi } from '../../api';

const { TextArea } = Input;

const SOURCE_COLORS = { local: 'green', remote: 'blue', manual: 'orange' };
const SOURCE_LABELS = { local: '本地', remote: '远端', manual: '物理机' };
const DEPLOY_MODE_LABELS = { 'k8s-local': '本地 K8s', 'k8s-remote': '远端 K8s', ansible: 'Ansible' };

function ConnectionConfigPanel({ mode, onModeChange, kubeconfig, onKubeconfigChange, connectResult, onTest, checking, discovering, onDiscover, discoveryResult, remoteInputMode, onRemoteInputModeChange, remoteServer, onRemoteServerChange, remoteToken, onRemoteTokenChange, hosts, onHostsChange, sshResult, onSSHCheck, sshChecking }) {
  const addHost = () => onHostsChange([...hosts, { hostname: '', ip: '', ssh_user: 'root', ssh_port: 22, role: 'generic' }]);
  const removeHost = (i) => { if (hosts.length > 1) onHostsChange(hosts.filter((_, idx) => idx !== i)); };
  const updateHost = (i, f, v) => { const u = [...hosts]; u[i] = { ...u[i], [f]: v }; onHostsChange(u); };

  const buildKubeconfig = (server, token) => `apiVersion: v1\nkind: Config\nclusters:\n- cluster:\n    server: ${server}\n    insecure-skip-tls-verify: true\n  name: remote-cluster\ncontexts:\n- context:\n    cluster: remote-cluster\n    user: remote-user\n  name: remote-context\ncurrent-context: remote-context\nusers:\n- name: remote-user\n  user:\n    token: ${token}`;

  const k8sConnected = connectResult && connectResult.connected && connectResult.permissions === 'cluster-admin';

  return (
    <>
      <Card size="small" title="选择连接方式" style={{ marginBottom: 16 }}>
        <Radio.Group value={mode} onChange={(e) => onModeChange(e.target.value)}>
          <Space>
            <Radio value="local">本地集群</Radio>
            <Radio value="remote">远端集群</Radio>
            <Radio value="manual">物理机</Radio>
          </Space>
        </Radio.Group>
      </Card>

      {mode === 'local' && (
        <Card size="small" title="本地集群配置" style={{ marginBottom: 16 }}>
          {discovering ? <Spin /> : (
            discoveryResult?.discovered ? (
              <div>
                <Space style={{ marginBottom: 8 }}>
                  <Tag color="green">已发现 Kubeconfig</Tag>
                  {discoveryResult.cluster_name && <Tag color="blue">{discoveryResult.cluster_name}</Tag>}
                  {discoveryResult.error && <Tag color="red">解析错误</Tag>}
                  {connectResult && <Tag color={k8sConnected ? 'green' : 'orange'}>节点: {connectResult.node_count} | 权限: {connectResult.permissions}</Tag>}
                </Space>
                {discoveryResult.error && <Alert type="error" message={discoveryResult.error} style={{ marginBottom: 8 }} />}
                <Collapse items={[{ key: 'kc', label: '查看/编辑 Kubeconfig', children: (
                  <TextArea rows={6} value={kubeconfig} onChange={(e) => onKubeconfigChange(e.target.value)} style={{ fontFamily: 'monospace' }} />
                )}]} />
                <Space style={{ marginTop: 8 }}>
                  <Button type="primary" size="small" loading={checking} onClick={onTest}>测试连接</Button>
                  <Button size="small" onClick={onDiscover} loading={discovering}>重新发现</Button>
                </Space>
                {connectResult?.error && <Alert type="warning" message={connectResult.error} style={{ marginTop: 8 }} />}
              </div>
            ) : <Alert type="warning" message="未发现本地集群" description={discoveryResult?.error} />
          )}
        </Card>
      )}

      {mode === 'remote' && (
        <Card size="small" title="远端集群配置" style={{ marginBottom: 16 }}>
          <Radio.Group value={remoteInputMode} onChange={(e) => onRemoteInputModeChange(e.target.value)} style={{ marginBottom: 12 }}>
            <Radio value="kubeconfig">粘贴 Kubeconfig</Radio>
            <Radio value="api-server">API 地址 + Token</Radio>
          </Radio.Group>
          {remoteInputMode === 'kubeconfig' ? (
            <TextArea rows={8} value={kubeconfig} onChange={(e) => onKubeconfigChange(e.target.value)} placeholder="粘贴 kubeconfig YAML..." style={{ fontFamily: 'monospace' }} />
          ) : (
            <Space direction="vertical" style={{ width: '100%' }}>
              <Input placeholder="API Server (如 https://192.168.1.100:6443)" value={remoteServer} onChange={(e) => onRemoteServerChange(e.target.value)} />
              <Input placeholder="Bearer Token" value={remoteToken} onChange={(e) => onRemoteTokenChange(e.target.value)} />
            </Space>
          )}
          <Button type="primary" size="small" loading={checking} onClick={onTest} style={{ marginTop: 8 }}>测试连接</Button>
          {connectResult && <Tag color={k8sConnected ? 'green' : 'orange'} style={{ marginTop: 8 }}>节点: {connectResult.node_count} | 权限: {connectResult.permissions}</Tag>}
          {connectResult?.error && <Alert type="warning" message={connectResult.error} style={{ marginTop: 8 }} />}
        </Card>
      )}

      {mode === 'manual' && (
        <Card size="small" title="主机列表" style={{ marginBottom: 16 }}>
          {hosts.map((host, i) => (
            <div key={i} style={{ display: 'flex', gap: 8, marginBottom: 8, alignItems: 'center' }}>
              <Input placeholder="主机名" value={host.hostname} onChange={(e) => updateHost(i, 'hostname', e.target.value)} style={{ width: 120 }} />
              <Input placeholder="IP" value={host.ip} onChange={(e) => updateHost(i, 'ip', e.target.value)} style={{ width: 120 }} />
              <Input placeholder="SSH用户" value={host.ssh_user} onChange={(e) => updateHost(i, 'ssh_user', e.target.value)} style={{ width: 80 }} />
              <Input placeholder="端口" value={host.ssh_port} onChange={(e) => updateHost(i, 'ssh_port', parseInt(e.target.value) || 22)} style={{ width: 60 }} />
              <Select value={host.role} onChange={(v) => updateHost(i, 'role', v)} style={{ width: 100 }} options={[
                { value: 'master', label: 'Master' }, { value: 'worker', label: 'Worker' }, { value: 'generic', label: '通用' },
              ]} />
              <Button danger size="small" onClick={() => removeHost(i)} disabled={hosts.length === 1}>移除</Button>
            </div>
          ))}
          <Space>
            <Button onClick={addHost}>添加主机</Button>
            <Button type="primary" size="small" loading={sshChecking} onClick={onSSHCheck} disabled={!hosts.every(h => h.hostname && h.ip)}>检查SSH</Button>
          </Space>
          {sshResult && (
            <Table size="small" style={{ marginTop: 8 }} dataSource={sshResult.hosts} rowKey="ip" pagination={false}
              columns={[
                { title: '主机', dataIndex: 'hostname' }, { title: 'IP', dataIndex: 'ip' },
                { title: '可达', dataIndex: 'reachable', render: v => v ? <Tag color="green">是</Tag> : <Tag color="red">否</Tag> },
                { title: '错误', dataIndex: 'error' },
              ]}
            />
          )}
        </Card>
      )}
    </>
  );
}

export default function ClusterList() {
  const [clusters, setClusters] = useState([]);
  const [loading, setLoading] = useState(false);
  const [createModal, setCreateModal] = useState(false);
  const [editModal, setEditModal] = useState(false);
  const [editCluster, setEditCluster] = useState(null);
  const [editKubeconfig, setEditKubeconfig] = useState('');
  const [editConnectResult, setEditConnectResult] = useState(null);
  const [editChecking, setEditChecking] = useState(false);
  const [editForm] = Form.useForm();
  const [createForm] = Form.useForm();

  const [connectionMode, setConnectionMode] = useState('local');
  const [kubeconfig, setKubeconfig] = useState('');
  const [discoveryResult, setDiscoveryResult] = useState(null);
  const [connectResult, setConnectResult] = useState(null);
  const [checking, setChecking] = useState(false);
  const [discovering, setDiscovering] = useState(false);
  const [remoteInputMode, setRemoteInputMode] = useState('kubeconfig');
  const [remoteServer, setRemoteServer] = useState('');
  const [remoteToken, setRemoteToken] = useState('');

  const defaultHosts = [{ hostname: '', ip: '', ssh_user: 'root', ssh_port: 22, role: 'generic' }];
  const [hosts, setHosts] = useState(defaultHosts);
  const [sshResult, setSshResult] = useState(null);
  const [sshChecking, setSshChecking] = useState(false);
  const discoveryCalled = useRef(false);

  const fetchClusters = async () => {
    setLoading(true);
    try {
      const data = await clusterApi.list();
      setClusters(data?.items || []);
    } catch (e) {
      message.error(e.message);
    }
    setLoading(false);
  };

  useEffect(() => { fetchClusters(); }, []);

  const handleLocalDiscovery = async () => {
    setDiscovering(true);
    try {
      const res = await bootstrapApi.localDiscovery();
      setDiscoveryResult(res);
      if (res.discovered && res.kubeconfig_content) {
        setKubeconfig(res.kubeconfig_content);
        if (res.cluster_info) {
          setConnectResult(res.cluster_info);
        }
      }
    } catch (e) {
      setDiscoveryResult({ discovered: false, error: e.message });
    }
    setDiscovering(false);
  };

  const handleTestConnection = async () => {
    setChecking(true);
    try {
      let testConfig = kubeconfig;
      if (connectionMode === 'remote' && remoteInputMode === 'api-server') {
        testConfig = buildKubeconfig(remoteServer, remoteToken);
        setKubeconfig(testConfig);
      }
      const res = await bootstrapApi.connectivity(testConfig);
      setConnectResult(res);
    } catch (e) {
      setConnectResult({ connected: false, error: e.message });
    }
    setChecking(false);
  };

  const buildKubeconfig = (server, token) => {
    return `apiVersion: v1\nkind: Config\nclusters:\n- cluster:\n    server: ${server}\n    insecure-skip-tls-verify: true\n  name: remote-cluster\ncontexts:\n- context:\n    cluster: remote-cluster\n    user: remote-user\n  name: remote-context\ncurrent-context: remote-context\nusers:\n- name: remote-user\n  user:\n    token: ${token}`;
  };

  const handleSSHCheck = async () => {
    setSshChecking(true);
    try {
      const res = await bootstrapApi.sshCheck(hosts);
      setSshResult(res);
    } catch (e) {
      setSshResult({ hosts: hosts.map(h => ({ ip: h.ip, hostname: h.hostname, reachable: false, error: e.message })) });
    }
    setSshChecking(false);
  };

  const handleModeChange = (mode) => {
    setConnectionMode(mode);
    setKubeconfig('');
    setDiscoveryResult(null);
    setConnectResult(null);
    setSshResult(null);
    const deployModeMap = { local: 'k8s-local', remote: 'k8s-remote', manual: 'ansible' };
    const sourceMap = { local: 'local', remote: 'remote', manual: 'manual' };
    createForm.setFieldsValue({ deploy_mode: deployModeMap[mode], source: sourceMap[mode] });
    if (mode === 'local') handleLocalDiscovery();
  };

  const resetCreateState = () => {
    setConnectionMode('local');
    setKubeconfig('');
    setDiscoveryResult(null);
    setConnectResult(null);
    setSshResult(null);
    setHosts(defaultHosts);
    setRemoteInputMode('kubeconfig');
    setRemoteServer('');
    setRemoteToken('');
    discoveryCalled.current = false;
  };

  const handleOpenCreate = () => {
    resetCreateState();
    setCreateModal(true);
    createForm.setFieldsValue({ name: '', environment: 'development', deploy_mode: 'k8s-local', source: 'local' });
    handleLocalDiscovery();
  };

  const handleCreate = async () => {
    try {
      const values = await createForm.validateFields();

      let finalKubeconfig = '';
      if (connectionMode === 'local') {
        finalKubeconfig = kubeconfig;
      } else if (connectionMode === 'remote') {
        if (remoteInputMode === 'api-server') {
          finalKubeconfig = buildKubeconfig(remoteServer, remoteToken);
        } else {
          finalKubeconfig = kubeconfig;
        }
      }

      if (connectionMode !== 'manual' && !finalKubeconfig) {
        message.error('请先配置集群连接信息');
        return;
      }

      values.kube_config = finalKubeconfig;
      const cluster = await clusterApi.create(values);

      if (connectionMode === 'manual') {
        for (const host of hosts) {
          await clusterApi.addNode(cluster.id, {
            hostname: host.hostname, ip: host.ip, role: host.role,
            ssh_user: host.ssh_user, ssh_port: host.ssh_port,
          });
        }
      }

      message.success('集群创建成功');
      setCreateModal(false);
      resetCreateState();
      fetchClusters();
    } catch (e) {
      if (e.message) message.error(e.message);
    }
  };

  const handleOpenEdit = async (cluster) => {
    setEditCluster(cluster);
    setEditKubeconfig(cluster.kube_config || '');
    setEditConnectResult(null);
    editForm.setFieldsValue({
      name: cluster.name,
      description: cluster.description || '',
      environment: cluster.environment,
      deploy_mode: cluster.deploy_mode,
      source: cluster.source,
    });
    setEditModal(true);
  };

  const handleEditTestConnection = async () => {
    setEditChecking(true);
    try {
      const res = await bootstrapApi.connectivity(editKubeconfig);
      setEditConnectResult(res);
    } catch (e) {
      setEditConnectResult({ connected: false, error: e.message });
    }
    setEditChecking(false);
  };

  const handleEditSave = async () => {
    try {
      const values = await editForm.validateFields();
      values.kube_config = editKubeconfig;
      await clusterApi.update(editCluster.id, values);
      message.success('集群更新成功');
      setEditModal(false);
      fetchClusters();
    } catch (e) {
      if (e.message) message.error(e.message);
    }
  };

  const handleDelete = async (id) => {
    try {
      await clusterApi.delete(id);
      message.success('集群已删除');
      fetchClusters();
    } catch (e) {
      message.error(e.message);
    }
  };

  const k8sConnected = connectResult && connectResult.connected && connectResult.permissions === 'cluster-admin';
  const hostsValid = hosts.every(h => h.hostname && h.ip);
  const canCreate = connectionMode === 'manual' ? hostsValid : k8sConnected;

  const editK8sConnected = editConnectResult && editConnectResult.connected && editConnectResult.permissions === 'cluster-admin';

  const statusColors = { active: 'green', creating: 'blue', failed: 'red', ready: 'green' };

  const columns = [
    { title: '集群名称', dataIndex: 'name', key: 'name' },
    { title: '环境', dataIndex: 'environment', key: 'environment' },
    { title: '来源', dataIndex: 'source', key: 'source', render: (s) => <Tag color={SOURCE_COLORS[s] || 'default'}>{SOURCE_LABELS[s] || s || '-'}</Tag> },
    { title: '部署模式', dataIndex: 'deploy_mode', key: 'deploy_mode', render: (m) => DEPLOY_MODE_LABELS[m] || m },
    { title: 'Kubeconfig', dataIndex: 'kube_config', key: 'kube_config', render: (kc) => kc ? <Tag color="green">已配置</Tag> : <Tag color="orange">未配置</Tag> },
    { title: '状态', dataIndex: 'status', key: 'status', render: (s) => <Tag color={statusColors[s]}>{s}</Tag> },
    { title: '操作', key: 'action', render: (_, r) => (
      <Space>
        <Button size="small" type="link" onClick={() => handleOpenEdit(r)}>编辑</Button>
        <Popconfirm title="确认删除该集群？" onConfirm={() => handleDelete(r.id)}>
          <Button size="small" danger>删除</Button>
        </Popconfirm>
      </Space>
    )},
  ];

  return (
    <div>
      <Space style={{ marginBottom: 16 }}>
        <Button type="primary" onClick={handleOpenCreate}>新建集群</Button>
        <Button onClick={fetchClusters}>刷新</Button>
      </Space>
      <Table rowKey="id" dataSource={clusters} columns={columns} loading={loading} />

      <Modal title="新建集群" open={createModal} onOk={handleCreate} onCancel={() => { setCreateModal(false); resetCreateState(); }} width={700} okText="创建" okButtonProps={{ disabled: !canCreate }}>
        <Form form={createForm} layout="vertical" initialValues={{ name: '', environment: 'development', deploy_mode: 'k8s-local', source: 'local' }}>
          <Form.Item name="name" label="集群名称" rules={[{ required: true }]}>
            <Input placeholder="如 polaris-cluster" />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input />
          </Form.Item>
          <Form.Item name="environment" label="环境类型">
            <Select options={[
              { value: 'development', label: '开发' },
              { value: 'testing', label: '测试' },
              { value: 'production', label: '生产' },
            ]} />
          </Form.Item>

          <Form.Item name="deploy_mode" hidden><Input /></Form.Item>
          <Form.Item name="source" hidden><Input /></Form.Item>

          <ConnectionConfigPanel
            mode={connectionMode} onModeChange={handleModeChange}
            kubeconfig={kubeconfig} onKubeconfigChange={setKubeconfig}
            connectResult={connectResult} onTest={handleTestConnection} checking={checking}
            discovering={discovering} onDiscover={handleLocalDiscovery} discoveryResult={discoveryResult}
            remoteInputMode={remoteInputMode} onRemoteInputModeChange={setRemoteInputMode}
            remoteServer={remoteServer} onRemoteServerChange={setRemoteServer}
            remoteToken={remoteToken} onRemoteTokenChange={setRemoteToken}
            hosts={hosts} onHostsChange={setHosts}
            sshResult={sshResult} onSSHCheck={handleSSHCheck} sshChecking={sshChecking}
          />
        </Form>
      </Modal>

      <Modal title="编辑集群" open={editModal} onOk={handleEditSave} onCancel={() => setEditModal(false)} width={600} okText="保存">
        <Form form={editForm} layout="vertical">
          <Form.Item name="name" label="集群名称" rules={[{ required: true }]}>
            <Input />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input />
          </Form.Item>
          <Form.Item name="environment" label="环境类型">
            <Select options={[
              { value: 'development', label: '开发' },
              { value: 'testing', label: '测试' },
              { value: 'production', label: '生产' },
            ]} />
          </Form.Item>
          <Form.Item name="deploy_mode" label="部署模式">
            <Select options={[
              { value: 'k8s-local', label: '本地 K8s' },
              { value: 'k8s-remote', label: '远端 K8s' },
              { value: 'ansible', label: 'Ansible' },
            ]} />
          </Form.Item>
          <Form.Item name="source" label="来源">
            <Select options={[
              { value: 'local', label: '本地' },
              { value: 'remote', label: '远端' },
              { value: 'manual', label: '物理机' },
            ]} />
          </Form.Item>

          {editCluster?.deploy_mode !== 'ansible' && (
            <Card size="small" title="Kubeconfig 配置" style={{ marginBottom: 16 }}>
              <TextArea rows={8} value={editKubeconfig} onChange={(e) => setEditKubeconfig(e.target.value)} placeholder="粘贴 kubeconfig YAML..." style={{ fontFamily: 'monospace' }} />
              <Button type="primary" size="small" loading={editChecking} onClick={handleEditTestConnection} style={{ marginTop: 8 }}>测试连接</Button>
              {editConnectResult && <Tag color={editK8sConnected ? 'green' : 'orange'} style={{ marginTop: 8 }}>节点: {editConnectResult.node_count} | 权限: {editConnectResult.permissions}</Tag>}
              {editConnectResult?.error && <Alert type="warning" message={editConnectResult.error} style={{ marginTop: 8 }} />}
            </Card>
          )}
        </Form>
      </Modal>
    </div>
  );
}