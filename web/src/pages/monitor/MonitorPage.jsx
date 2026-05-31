import { useState, useEffect } from 'react';
import { Card, Row, Col, Tag, Spin, Select, message } from 'antd';
import { monitorApi } from '../../api';

export default function MonitorPage() {
  const [clusterId, setClusterId] = useState('');
  const [overview, setOverview] = useState(null);
  const [loading, setLoading] = useState(false);

  const fetchHealth = async () => {
    if (!clusterId) return;
    setLoading(true);
    try {
      const data = await monitorApi.health(clusterId);
      setOverview(data);
    } catch (e) {
      message.error(e.message);
    }
    setLoading(false);
  };

  useEffect(() => { fetchHealth(); }, [clusterId]);

  const stateColors = { healthy: 'green', warning: 'orange', error: 'red', unknown: 'gray' };

  return (
    <div>
      <Card title="组件监控" style={{ marginBottom: 16 }}>
        <Select style={{ width: 300 }} placeholder="选择集群ID" value={clusterId} onChange={(v) => { setClusterId(v); }} />
      </Card>
      {loading && <Spin />}
      {overview && (
        <Row gutter={16}>
          <Col span={24}>
            <Card title="集群健康概览">
              <Tag color={stateColors[overview.overall_status]} style={{ fontSize: 16 }}>
                整体状态: {overview.overall_status}
              </Tag>
            </Card>
          </Col>
          {overview.components && Object.entries(overview.components).map(([name, state]) => (
            <Col span={6} key={name}>
              <Card>
                <Tag color={stateColors[state]}>{name}: {state}</Tag>
              </Card>
            </Col>
          ))}
        </Row>
      )}
    </div>
  );
}