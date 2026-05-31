import { useState, useEffect, useRef } from 'react';
import { Button, Card, Typography, Steps, List, Space, Tag } from 'antd';
import { useNavigate } from 'react-router-dom';
import { useBootstrap } from '../../context/BootstrapContext';
import { deployApi } from '../../api';

const { Title, Text } = Typography;

export default function DeployPage() {
  const { state, update } = useBootstrap();
  const navigate = useNavigate();
  const [deploying, setDeploying] = useState(false);
  const [tasks, setTasks] = useState([]);
  const [logs, setLogs] = useState([]);
  const [ansibleLogs, setAnsibleLogs] = useState([]);
  const eventSourceRef = useRef(null);

  const clusterId = state.cluster?.id;
  const isAnsible = state.cluster?.deploy_mode === 'ansible';

  const startDeploy = async () => {
    setDeploying(true);
    setLogs([]);
    setAnsibleLogs([]);
    try {
      await deployApi.deploy(clusterId, {
        components: ['hdfs', 'flink', 'starrocks'],
        kubeconfig: state.kubeconfig,
      });

      if (!isAnsible) {
        eventSourceRef.current = new EventSource(`/api/v1/deploy/${clusterId}/logs/stream`);
        eventSourceRef.current.onmessage = (e) => {
          const data = JSON.parse(e.data);
          setTasks(data);
          data.forEach((t) => {
            setLogs((prev) => [...prev, { time: new Date().toLocaleTimeString(), task: t }]);
          });
          const allDone = data.every((t) => t.status === 'completed' || t.status === 'failed');
          if (allDone && data.length > 0) {
            eventSourceRef.current.close();
            setDeploying(false);
            if (data.every((t) => t.status === 'completed')) {
              navigate('/bootstrap/handover');
            }
          }
        };
      } else {
        pollAnsibleStatus();
      }
    } catch (e) {
      setLogs((prev) => [...prev, { time: new Date().toLocaleTimeString(), error: e.message }]);
      setDeploying(false);
    }
  };

  const pollAnsibleStatus = async () => {
    const poll = async () => {
      try {
        const taskList = await deployApi.status(clusterId);
        setTasks(taskList);
        setAnsibleLogs(taskList.map(t => ({
          component: t.task_type,
          status: t.status,
          progress: t.progress,
          error: t.error_msg,
          output: t.log_output,
        })));

        const allDone = taskList.every(t => t.status === 'completed' || t.status === 'failed');
        if (allDone && taskList.length > 0) {
          setDeploying(false);
          if (taskList.every(t => t.status === 'completed')) {
            navigate('/bootstrap/handover');
          }
        } else {
          setTimeout(poll, 3000);
        }
      } catch (e) {
        setTimeout(poll, 3000);
      }
    };
    poll();
  };

  useEffect(() => {
    return () => {
      if (eventSourceRef.current) eventSourceRef.current.close();
    };
  }, []);

  return (
    <div style={{ maxWidth: 800, margin: '40px auto' }}>
      <Title level={2}>Deploy Components</Title>
      <Space>
        <Tag color={isAnsible ? 'orange' : 'blue'}>
          {isAnsible ? 'Ansible Deployment' : state.connectionMode === 'local' ? 'Local K8s Deployment' : 'Remote K8s Deployment'}
        </Tag>
      </Space>
      <Text type="secondary" style={{ marginLeft: 8 }}>
        {isAnsible ? 'Deploying via Ansible to host list.' : 'Deploying to your Kubernetes cluster.'}
      </Text>

      <Card style={{ marginTop: 24 }}>
        {!deploying && tasks.length === 0 && (
          <Button type="primary" size="large" onClick={startDeploy}>
            Start Deployment
          </Button>
        )}

        {!isAnsible && tasks.length > 0 && (
          <Steps
            direction="vertical"
            items={tasks.map((t) => ({
              title: t.task_type || 'Deploy',
              status: t.status === 'completed' ? 'finish' : t.status === 'failed' ? 'error' : 'process',
              description: `Progress: ${t.progress}% | ${t.error_msg || ''}`,
            }))}
          />
        )}

        {isAnsible && ansibleLogs.length > 0 && (
          <Steps
            direction="vertical"
            items={ansibleLogs.map((log) => ({
              title: log.component || 'Deploy',
              status: log.status === 'completed' ? 'finish' : log.status === 'failed' ? 'error' : 'process',
              description: (
                <div>
                  <Text>Progress: {log.progress}% {log.error ? `| Error: ${log.error}` : ''}</Text>
                  {log.output && (
                    <Card size="small" style={{ marginTop: 8, maxHeight: 200, overflow: 'auto' }}>
                      <pre style={{ fontSize: 12 }}>{log.output}</pre>
                    </Card>
                  )}
                </div>
              ),
            }))}
          />
        )}
      </Card>

      {!isAnsible && logs.length > 0 && (
        <Card title="Deploy Log" style={{ marginTop: 16 }}>
          <List
            size="small"
            dataSource={logs}
            renderItem={(item) => (
              <List.Item>
                <Text>{item.time}</Text>
                <Text>{item.error || `Task: ${item.task?.task_type} - ${item.task?.status} (${item.task?.progress}%)`}</Text>
              </List.Item>
            )}
          />
        </Card>
      )}

      {!deploying && tasks.some((t) => t.status === 'failed') && (
        <Space style={{ marginTop: 16 }}>
          <Button onClick={() => navigate('/bootstrap/configure')}>Back</Button>
          <Button type="primary" onClick={startDeploy}>Retry</Button>
        </Space>
      )}
    </div>
  );
}