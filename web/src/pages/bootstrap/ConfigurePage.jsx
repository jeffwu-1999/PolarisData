import { useState } from 'react';
import { Button, Card, Form, InputNumber, Select, Typography, Space, Input, Alert, Tag } from 'antd';
import { useNavigate } from 'react-router-dom';
import { useBootstrap } from '../../context/BootstrapContext';
import { clusterApi } from '../../api';

const { Title, Text } = Typography;

const MODE_MANUAL_HOSTS = 'manual-hosts';

export default function ConfigurePage() {
  const { state, update } = useBootstrap();
  const navigate = useNavigate();
  const [creating, setCreating] = useState(false);

  const isAnsible = state.connectionMode === MODE_MANUAL_HOSTS;

  const onFinish = async (values) => {
    setCreating(true);
    try {
      const config = { namespace: values.namespace, components: values.components };

      let deployMode, source;
      if (state.connectionMode === 'local') {
        deployMode = 'k8s-local';
        source = 'local';
      } else if (state.connectionMode === 'manual-cluster') {
        deployMode = 'k8s-remote';
        source = 'remote';
      } else {
        deployMode = 'ansible';
        source = 'manual';
      }

      const cluster = await clusterApi.create({
        name: values.name || 'polaris-cluster',
        description: values.description || 'Polaris big data cluster',
        environment: values.environment || 'production',
        deploy_mode: deployMode,
        source: source,
        kube_config: state.kubeconfig || '',
      });

      if (state.connectionMode === MODE_MANUAL_HOSTS) {
        for (const host of state.hostList) {
          await clusterApi.addNode(cluster.id, {
            hostname: host.hostname,
            ip: host.ip,
            role: host.role,
            ssh_user: host.ssh_user,
            ssh_port: host.ssh_port,
          });
        }
      }

      update({ cluster, config });
      navigate('/bootstrap/deploy');
    } catch (e) {
      alert('Failed to create cluster: ' + e.message);
    }
    setCreating(false);
  };

  return (
    <div style={{ maxWidth: 800, margin: '40px auto' }}>
      <Title level={2}>Configure Your Cluster</Title>
      <Space>
        <Tag color={isAnsible ? 'orange' : 'blue'}>
          {isAnsible ? 'Ansible Mode' : state.connectionMode === 'local' ? 'Local K8s' : 'Remote K8s'}
        </Tag>
      </Space>

      <Card style={{ marginTop: 24 }}>
        <Form
          layout="vertical"
          initialValues={{
            name: 'polaris-cluster',
            namespace: state.config.namespace,
            environment: 'production',
            components: state.config.components,
          }}
          onFinish={onFinish}
        >
          <Form.Item label="Cluster Name" name="name">
            <Input />
          </Form.Item>
          <Form.Item label="Description" name="description">
            <Input />
          </Form.Item>
          <Form.Item label="Environment" name="environment">
            <Select options={[
              { value: 'production', label: 'Production' },
              { value: 'staging', label: 'Staging' },
              { value: 'development', label: 'Development' },
            ]} />
          </Form.Item>

          {!isAnsible && (
            <>
              <Form.Item label="Namespace" name="namespace">
                <Input />
              </Form.Item>

              <Title level={4}>Component Sizing</Title>
              <Form.Item label="StarRocks FE Replicas" name={['components', 'starrocks', 'feReplicas']}>
                <InputNumber min={1} max={10} />
              </Form.Item>
              <Form.Item label="StarRocks BE Replicas" name={['components', 'starrocks', 'beReplicas']}>
                <InputNumber min={1} max={20} />
              </Form.Item>
              <Form.Item label="Flink TaskManager Replicas" name={['components', 'flink', 'taskManagerReplicas']}>
                <InputNumber min={1} max={20} />
              </Form.Item>
              <Form.Item label="HDFS DataNode Count" name={['components', 'hdfs', 'dataNodeCount']}>
                <InputNumber min={1} max={20} />
              </Form.Item>
            </>
          )}

          {isAnsible && (
            <>
              <Alert type="info" message="Hosts will be deployed via Ansible. Nodes are already configured in the Connect step." style={{ marginBottom: 16 }} />
              <Title level={4}>Deployment Components</Title>
              <Text type="secondary">Select which big data components to deploy to the hosts.</Text>
            </>
          )}

          <Space>
            <Button onClick={() => navigate('/bootstrap/connect')}>Back</Button>
            <Button type="primary" htmlType="submit" loading={creating}>Create Cluster</Button>
          </Space>
        </Form>
      </Card>
    </div>
  );
}