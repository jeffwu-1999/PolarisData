import { useState, useEffect, useRef } from 'react';
import { Card, Select, Button, Tag, Space, Progress, Collapse, Alert, message } from 'antd';
import { deployApi, clusterApi } from '../../api';

const DEPLOY_MODE_LABELS = { 'k8s-local': '本地 K8s', 'k8s-remote': '远端 K8s', ansible: 'Ansible' };
const SOURCE_LABELS = { local: '本地', remote: '远端', manual: '物理机' };

const COMPONENT_LABELS = { hdfs: 'HDFS', spark: 'Spark', flink: 'Flink', starrocks: 'StarRocks', 'polaris-platform': 'Polaris 平台' };

const STATUS_COLORS = { pending: 'default', running: 'blue', completed: 'green', failed: 'red' };

export default function DeployPage() {
  const [clusters, setClusters] = useState([]);
  const [clusterId, setClusterId] = useState('');
  const [selected, setSelected] = useState([]);
  const [deploying, setDeploying] = useState(false);
  const [tasks, setTasks] = useState(null);
  const [parentTask, setParentTask] = useState(null);
  const [versions, setVersions] = useState([]);
  const pollRef = useRef(null);

  useEffect(() => {
    clusterApi.list().then((data) => setClusters(data?.items || [])).catch(() => {});
    deployApi.versions().then(setVersions).catch(() => {});
    return () => { if (pollRef.current) clearInterval(pollRef.current); };
  }, []);

  const handleDeploy = async () => {
    if (!clusterId) { message.error('请选择集群'); return; }
    if (selected.length === 0) { message.error('请选择组件'); return; }

    const cluster = clusters.find(c => c.id === clusterId);
    if (cluster?.deploy_mode !== 'ansible' && !cluster?.kube_config) {
      message.error('该集群未配置 Kubeconfig，请先在集群管理页面配置连接信息');
      return;
    }

    setDeploying(true);
    try {
      const res = await deployApi.deploy(clusterId, { components: selected });
      message.success('部署已启动');
      startPolling();
    } catch (e) {
      message.error(e.message);
      setDeploying(false);
    }
  };

  const startPolling = () => {
    if (pollRef.current) clearInterval(pollRef.current);
    pollRef.current = setInterval(async () => {
      try {
        const data = await deployApi.status(clusterId);
        const parent = data?.find(t => t.task_type === 'deploy');
        const components = data?.filter(t => t.task_type !== 'deploy') || [];
        setParentTask(parent);
        setTasks(components);

        if (parent?.status === 'completed' || parent?.status === 'failed') {
          clearInterval(pollRef.current);
          pollRef.current = null;
          setDeploying(false);
          if (parent.status === 'completed') {
            message.success('部署完成');
          } else {
            message.error(`部署失败: ${parent.error_msg}`);
          }
        }
      } catch (e) {}
    }, 2000);
  };

  const clusterOptions = clusters.map((c) => ({
    value: c.id,
    label: `${c.name} [${SOURCE_LABELS[c.source] || c.deploy_mode} / ${DEPLOY_MODE_LABELS[c.deploy_mode] || c.deploy_mode}]`,
  }));

  const componentOptions = [
    { value: 'hdfs', label: 'HDFS' },
    { value: 'spark', label: 'Spark' },
    { value: 'flink', label: 'Flink' },
    { value: 'starrocks', label: 'StarRocks' },
  ];

  const overallProgress = parentTask?.progress || 0;
  const overallStatus = parentTask?.status || 'pending';

  return (
    <div>
      <Card title="一键部署" style={{ marginBottom: 16 }}>
        <Space direction="vertical" style={{ width: '100%' }}>
          <Select style={{ width: 350 }} placeholder="选择集群" options={clusterOptions} value={clusterId} onChange={setClusterId} />
          <Select mode="multiple" style={{ width: 350 }} placeholder="选择组件" options={componentOptions} value={selected} onChange={setSelected} />
          <Button type="primary" loading={deploying} onClick={handleDeploy} disabled={!clusterId || selected.length === 0}>
            一键部署
          </Button>
          <Tag>提示：如需创建新集群或配置连接，请前往「集群管理」页面</Tag>
        </Space>
      </Card>

      {parentTask && (
        <Card title="部署进度" style={{ marginBottom: 16 }}>
          <Progress
            percent={overallProgress}
            status={overallStatus === 'failed' ? 'exception' : overallStatus === 'completed' ? 'success' : 'active'}
            style={{ marginBottom: 16 }}
          />
          {overallStatus === 'failed' && parentTask.error_msg && (
            <Alert type="error" message={parentTask.error_msg} style={{ marginBottom: 16 }} />
          )}

          {tasks && tasks.length > 0 && (
            <Collapse items={tasks.map((t, i) => ({
              key: t.id || i,
              label: <Space>
                <Tag color={STATUS_COLORS[t.status]}>{t.status}</Tag>
                <span>{COMPONENT_LABELS[t.task_type] || t.task_type}</span>
                {t.progress > 0 && <span>{t.progress}%</span>}
              </Space>,
              children: (
                <div>
                  <Progress percent={t.progress} status={t.status === 'failed' ? 'exception' : t.status === 'completed' ? 'success' : 'active'} size="small" />
                  {t.error_msg && <Alert type="error" message={t.error_msg} style={{ marginTop: 8 }} />}
                </div>
              ),
            }))} />
          )}
        </Card>
      )}

      {versions.length > 0 && (
        <Card title="版本兼容矩阵" style={{ marginBottom: 16 }}>
          {versions.map((v, i) => (
            <Tag key={i}>HDFS:{v.HDFS} Spark:{v.Spark} Flink:{v.Flink} StarRocks:{v.StarRocks}</Tag>
          ))}
        </Card>
      )}
    </div>
  );
}