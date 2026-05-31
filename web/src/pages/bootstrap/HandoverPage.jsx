import { useState } from 'react';
import { Button, Card, Typography, Result, Space, Alert, Descriptions, Tag } from 'antd';
import { useBootstrap } from '../../context/BootstrapContext';
import { bootstrapApi } from '../../api';

const { Title, Text } = Typography;

export default function HandoverPage() {
  const { state } = useBootstrap();
  const [shuttingDown, setShuttingDown] = useState(false);
  const [done, setDone] = useState(false);
  const [chosenMode, setChosenMode] = useState(null);

  const isAnsible = state.connectionMode === 'manual-hosts';
  const isLocal = state.connectionMode === 'local';

  const inClusterURL = `http://polaris-platform-core.${state.config.namespace}.svc.cluster.local:8080`;

  const handleShutdown = async (mode) => {
    setShuttingDown(true);
    setChosenMode(mode);
    try {
      await bootstrapApi.shutdown(mode);
      setDone(true);
    } catch (e) {
      setDone(true);
    }
    setShuttingDown(false);
  };

  if (done) {
    return (
      <div style={{ maxWidth: 800, margin: '40px auto' }}>
        <Result
          status="success"
          title="Initialization Complete"
          subTitle={chosenMode === 'exit'
            ? 'Local binary has shut down. Access your production environment.'
            : 'Local binary is now running as an edge agent.'
          }
          extra={
            <Descriptions>
              {!isAnsible && <Descriptions.Item label="Production URL">{inClusterURL}</Descriptions.Item>}
              {isAnsible && <Descriptions.Item label="Deployment">Services deployed to specified hosts</Descriptions.Item>}
            </Descriptions>
          }
        />
      </div>
    );
  }

  return (
    <div style={{ maxWidth: 800, margin: '40px auto' }}>
      <Title level={2}>Handover</Title>
      <Space>
        <Tag color={isAnsible ? 'orange' : isLocal ? 'green' : 'blue'}>
          {isAnsible ? 'Ansible' : isLocal ? 'Local K8s' : 'Remote K8s'}
        </Tag>
      </Space>

      {isAnsible ? (
        <Text type="secondary" style={{ marginLeft: 8 }}>Services have been deployed to specified hosts via Ansible.</Text>
      ) : isLocal ? (
        <Text type="secondary" style={{ marginLeft: 8 }}>The in-cluster control plane is ready. Services are running on the local K8s cluster.</Text>
      ) : (
        <Text type="secondary" style={{ marginLeft: 8 }}>The in-cluster control plane is ready. Choose how to handle the local binary.</Text>
      )}

      <Card style={{ marginTop: 24 }}>
        <Descriptions column={1}>
          {!isAnsible && <Descriptions.Item label="In-Cluster URL">{inClusterURL}</Descriptions.Item>}
          <Descriptions.Item label="Cluster">{state.cluster?.name}</Descriptions.Item>
          {!isAnsible && <Descriptions.Item label="Namespace">{state.config.namespace}</Descriptions.Item>}
          {isAnsible && <Descriptions.Item label="Hosts">{state.hostList?.length || 0} nodes</Descriptions.Item>}
        </Descriptions>
      </Card>

      {!isAnsible && (
        <Card style={{ marginTop: 16 }} title="Choose Handover Mode">
          <Space direction="vertical" style={{ width: '100%' }}>
            <Alert type="info" message="Option A: Shut down the local binary. The web UI will become inaccessible locally." />
            <Button
              type="primary"
              loading={shuttingDown}
              onClick={() => handleShutdown('exit')}
              block
            >
              Shut Down Local Binary (Exit)
            </Button>

            <Alert type="info" message="Option B: Keep as edge agent. The binary continues collecting OS metrics and reporting to the in-cluster control plane." />
            <Button
              loading={shuttingDown}
              onClick={() => handleShutdown('agent')}
              block
            >
              Keep as Edge Agent (Agent Mode)
            </Button>
          </Space>
        </Card>
      )}

      {isAnsible && (
        <Card style={{ marginTop: 16 }} title="Deployment Complete">
          <Alert type="success" message="Big data components have been deployed to your hosts via Ansible. You can manage them through the cluster management page." />
        </Card>
      )}
    </div>
  );
}