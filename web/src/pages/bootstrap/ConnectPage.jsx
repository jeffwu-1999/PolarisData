import { useState, useEffect } from 'react';
import { Button, Input, Card, Result, Space, Typography, Alert, Radio, Table, Select, Tag, Collapse } from 'antd';
import { useNavigate } from 'react-router-dom';
import { useBootstrap } from '../../context/BootstrapContext';
import { bootstrapApi } from '../../api';

const { TextArea } = Input;
const { Title, Text } = Typography;

const MODE_LOCAL = 'local';
const MODE_REMOTE = 'remote';
const MODE_MANUAL_HOSTS = 'manual-hosts';

export default function ConnectPage() {
  const { state, update } = useBootstrap();
  const navigate = useNavigate();
  const [mode, setMode] = useState(state.connectionMode || MODE_LOCAL);
  const [kubeconfig, setKubeconfig] = useState(state.kubeconfig || '');
  const [checking, setChecking] = useState(false);
  const [result, setResult] = useState(state.connectivityResult);
  const [discoveryResult, setDiscoveryResult] = useState(state.localDiscoveryResult);
  const [sshResult, setSshResult] = useState(state.sshCheckResult);
  const [hosts, setHosts] = useState(state.hostList || [{ hostname: '', ip: '', ssh_user: 'root', ssh_port: 22, role: 'generic' }]);
  const [discovering, setDiscovering] = useState(false);
  const [sshChecking, setSshChecking] = useState(false);
  const [remoteServer, setRemoteServer] = useState('');
  const [remoteToken, setRemoteToken] = useState('');
  const [remoteInputMode, setRemoteInputMode] = useState('kubeconfig');

  useEffect(() => {
    if (mode === MODE_LOCAL && !discoveryResult) {
      handleLocalDiscovery();
    }
  }, []);

  const handleLocalDiscovery = async () => {
    setDiscovering(true);
    try {
      const res = await bootstrapApi.localDiscovery();
      setDiscoveryResult(res);
      update({ localDiscoveryResult: res });
      if (res.discovered && res.kubeconfig_content) {
        setKubeconfig(res.kubeconfig_content);
        update({ kubeconfig: res.kubeconfig_content });
        if (res.cluster_info) {
          setResult(res.cluster_info);
          update({ connectivityResult: res.cluster_info });
        }
      }
    } catch (e) {
      setDiscoveryResult({ discovered: false, error: e.message });
    }
    setDiscovering(false);
  };

  const handleTest = async () => {
    setChecking(true);
    try {
      let testConfig = kubeconfig;
      if (remoteInputMode === 'api-server' && remoteServer && remoteToken) {
        testConfig = buildKubeconfigFromAPIServer(remoteServer, remoteToken);
        setKubeconfig(testConfig);
      }
      const res = await bootstrapApi.connectivity(testConfig);
      setResult(res);
      update({ kubeconfig: testConfig, connectivityResult: res });
    } catch (e) {
      setResult({ connected: false, error: e.message });
    }
    setChecking(false);
  };

  const buildKubeconfigFromAPIServer = (server, token) => {
    return `apiVersion: v1
kind: Config
clusters:
- cluster:
    server: ${server}
    insecure-skip-tls-verify: true
  name: remote-cluster
contexts:
- context:
    cluster: remote-cluster
    user: remote-user
  name: remote-context
current-context: remote-context
users:
- name: remote-user
  user:
    token: ${token}`;
  };

  const handleSSHCheck = async () => {
    setSshChecking(true);
    try {
      const res = await bootstrapApi.sshCheck(hosts);
      setSshResult(res);
      update({ hostList: hosts, sshCheckResult: res });
    } catch (e) {
      setSshResult({ hosts: hosts.map(h => ({ ip: h.ip, hostname: h.hostname, reachable: false, error: e.message })) });
    }
    setSshChecking(false);
  };

  const addHost = () => {
    setHosts([...hosts, { hostname: '', ip: '', ssh_user: 'root', ssh_port: 22, role: 'generic' }]);
  };

  const removeHost = (index) => {
    if (hosts.length > 1) {
      setHosts(hosts.filter((_, i) => i !== index));
    }
  };

  const updateHost = (index, field, value) => {
    const updated = [...hosts];
    updated[index] = { ...updated[index], [field]: value };
    setHosts(updated);
  };

  const handleModeChange = (newMode) => {
    setMode(newMode);
    setResult(null);
    setDiscoveryResult(null);
    setSshResult(null);
    update({ connectionMode: newMode });
    if (newMode === MODE_LOCAL) {
      handleLocalDiscovery();
    }
  };

  const canProceedK8s = result && result.connected && result.permissions === 'cluster-admin';
  const canProceedHosts = hosts.every(h => h.hostname && h.ip) && (sshResult ? sshResult.hosts?.some(h => h.reachable) : true);
  const canProceed = mode === MODE_MANUAL_HOSTS ? canProceedHosts : canProceedK8s;

  const handleNext = () => {
    if (mode === MODE_MANUAL_HOSTS) {
      update({ hostList: hosts, connectionMode: MODE_MANUAL_HOSTS });
    } else {
      let finalKubeconfig = kubeconfig;
      if (mode === MODE_REMOTE && remoteInputMode === 'api-server') {
        finalKubeconfig = buildKubeconfigFromAPIServer(remoteServer, remoteToken);
      }
      update({ kubeconfig: finalKubeconfig, connectionMode: mode });
    }
    navigate('/bootstrap/configure');
  };

  return (
    <div style={{ maxWidth: 800, margin: '40px auto' }}>
      <Title level={2}>一键部署 - 选择部署目标</Title>
      <Text type="secondary">选择部署方式：本地集群自动发现、远端集群手动配置、或物理机主机部署</Text>

      <Card style={{ marginTop: 24 }}>
        <Radio.Group value={mode} onChange={(e) => handleModeChange(e.target.value)} style={{ marginBottom: 24 }}>
          <Space direction="vertical">
            <Radio value={MODE_LOCAL}>
              <Text strong>本地部署</Text>
              <Text type="secondary" style={{ marginLeft: 8 }}>自动检测本地 kubeconfig，一键部署到本地 K8s 集群</Text>
            </Radio>
            <Radio value={MODE_REMOTE}>
              <Text strong>远端部署</Text>
              <Text type="secondary" style={{ marginLeft: 8 }}>手动输入远端 K8s 集群 kubeconfig 或 API 地址 + Token</Text>
            </Radio>
            <Radio value={ MODE_MANUAL_HOSTS}>
              <Text strong>物理机部署 (Ansible)</Text>
              <Text type="secondary" style={{ marginLeft: 8 }}>输入主机列表，通过 Ansible 部署到物理机</Text>
            </Radio>
          </Space>
        </Radio.Group>
      </Card>

      {mode === MODE_LOCAL && (
        <Card style={{ marginTop: 16 }} title="本地集群">
          {discovering ? <Text>正在发现本地集群...</Text> : (
            discoveryResult ? (
              discoveryResult.discovered ? (
                <div>
                  <Space style={{ marginBottom: 16 }}>
                    <Tag color="green">已发现</Tag>
                    <Text>集群: {discoveryResult.cluster_name}</Text>
                  </Space>
                  {discoveryResult.tools && (
                    <Table
                      size="small"
                      dataSource={discoveryResult.tools}
                      rowKey="name"
                      pagination={false}
                      style={{ marginBottom: 16 }}
                      columns={[
                        { title: '工具', dataIndex: 'name', key: 'name' },
                        { title: '已安装', dataIndex: 'installed', key: 'installed', render: v => v ? <Tag color="green">是</Tag> : <Tag color="red">否</Tag> },
                        { title: '版本', dataIndex: 'version', key: 'version' },
                        { title: '状态', dataIndex: 'status', key: 'status', render: v => v ? <Tag color={v === 'running' ? 'green' : 'orange'}>{v}</Tag> : '-' },
                      ]}
                    />
                  )}
                  <Collapse style={{ marginBottom: 16 }} items={[{ key: 'kubeconfig', label: '查看/编辑 Kubeconfig', children: (
                    <TextArea
                      rows={8}
                      value={kubeconfig}
                      onChange={(e) => { setKubeconfig(e.target.value); update({ kubeconfig: e.target.value }); }}
                      style={{ fontFamily: 'monospace' }}
                    />
                  )}]} />
                  {result && (
                    <Result
                      status={result.connected && result.permissions === 'cluster-admin' ? 'success' : 'warning'}
                      title={result.connected ? '连接成功' : '连接失败'}
                      subTitle={`节点数: ${result.node_count || 0} | 权限: ${result.permissions || 'unknown'}`}
                      extra={result.error && <Alert type="warning" message={result.error} />}
                    />
                  )}
                  <Space style={{ marginTop: 12 }}>
                    <Button type="primary" loading={checking} onClick={handleTest}>测试连接</Button>
                    <Button onClick={handleLocalDiscovery} loading={discovering}>重新发现</Button>
                  </Space>
                </div>
              ) : (
                <Result status="warning" title="未发现本地集群" subTitle={discoveryResult.error} extra={<Button onClick={handleLocalDiscovery}>重新发现</Button>} />
              )
            ) : null
          )}
        </Card>
      )}

      {mode === MODE_REMOTE && (
        <Card style={{ marginTop: 16 }} title="远端集群配置">
          <Radio.Group value={remoteInputMode} onChange={(e) => setRemoteInputMode(e.target.value)} style={{ marginBottom: 16 }}>
            <Radio value="kubeconfig">粘贴 Kubeconfig</Radio>
            <Radio value="api-server">输入 API 地址 + Token</Radio>
          </Radio.Group>

          {remoteInputMode === 'kubeconfig' && (
            <TextArea
              rows={12}
              value={kubeconfig}
              onChange={(e) => setKubeconfig(e.target.value)}
              placeholder="粘贴 kubeconfig YAML..."
              style={{ fontFamily: 'monospace' }}
            />
          )}

          {remoteInputMode === 'api-server' && (
            <Space direction="vertical" style={{ width: '100%' }}>
              <Input
                placeholder="API Server 地址 (如 https://192.168.1.100:6443)"
                value={remoteServer}
                onChange={(e) => setRemoteServer(e.target.value)}
              />
              <Input
                placeholder="Bearer Token"
                value={remoteToken}
                onChange={(e) => setRemoteToken(e.target.value)}
              />
            </Space>
          )}

          <Space style={{ marginTop: 16 }}>
            <Button type="primary" loading={checking} onClick={handleTest} disabled={remoteInputMode === 'kubeconfig' ? !kubeconfig : !remoteServer || !remoteToken}>
              测试连接
            </Button>
          </Space>

          {result && (
            <Card style={{ marginTop: 16 }}>
              <Result
                status={result.connected ? (result.permissions === 'cluster-admin' ? 'success' : 'warning') : 'error'}
                title={result.connected ? '连接成功' : '连接失败'}
                subTitle={`节点数: ${result.node_count || 0} | 权限: ${result.permissions || 'unknown'}`}
                extra={result.error && <Alert type="warning" message={result.error} />}
              />
            </Card>
          )}
        </Card>
      )}

      {mode === MODE_MANUAL_HOSTS && (
        <Card style={{ marginTop: 16 }} title="主机列表">
          {hosts.map((host, index) => (
            <div key={index} style={{ display: 'flex', gap: 8, marginBottom: 8, alignItems: 'center' }}>
              <Input placeholder="主机名" value={host.hostname} onChange={(e) => updateHost(index, 'hostname', e.target.value)} style={{ width: 150 }} />
              <Input placeholder="IP 地址" value={host.ip} onChange={(e) => updateHost(index, 'ip', e.target.value)} style={{ width: 130 }} />
              <Input placeholder="SSH 用户" value={host.ssh_user} onChange={(e) => updateHost(index, 'ssh_user', e.target.value)} style={{ width: 100 }} />
              <Input placeholder="端口" value={host.ssh_port} onChange={(e) => updateHost(index, 'ssh_port', parseInt(e.target.value) || 22)} style={{ width: 70 }} />
              <Select value={host.role} onChange={(v) => updateHost(index, 'role', v)} style={{ width: 120 }} options={[
                { value: 'master', label: 'Master' },
                { value: 'worker', label: 'Worker' },
                { value: 'generic', label: '通用' },
              ]} />
              <Button danger size="small" onClick={() => removeHost(index)} disabled={hosts.length === 1}>移除</Button>
            </div>
          ))}
          <Space style={{ marginTop: 12 }}>
            <Button onClick={addHost}>添加主机</Button>
            <Button type="primary" loading={sshChecking} onClick={handleSSHCheck} disabled={!hosts.every(h => h.hostname && h.ip)}>
              检查 SSH 连通性
            </Button>
          </Space>
          {sshResult && (
            <Table
              size="small"
              style={{ marginTop: 16 }}
              dataSource={sshResult.hosts}
              rowKey="ip"
              pagination={false}
              columns={[
                { title: '主机名', dataIndex: 'hostname', key: 'hostname' },
                { title: 'IP', dataIndex: 'ip', key: 'ip' },
                { title: '可达', dataIndex: 'reachable', key: 'reachable', render: v => v ? <Tag color="green">是</Tag> : <Tag color="red">否</Tag> },
                { title: '错误', dataIndex: 'error', key: 'error' },
              ]}
            />
          )}
        </Card>
      )}

      <Space style={{ marginTop: 24 }}>
        <Button type="primary" disabled={!canProceed} onClick={handleNext}>
          下一步: 配置集群
        </Button>
      </Space>
    </div>
  );
}