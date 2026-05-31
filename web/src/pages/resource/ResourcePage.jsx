import { useState, useEffect } from 'react';
import { Card, Row, Col, Statistic, Select, Table, message } from 'antd';
import { monitorApi } from '../../api';

export default function ResourcePage() {
  const [clusterId, setClusterId] = useState('');
  const [overview, setOverview] = useState(null);
  const [componentUsage, setComponentUsage] = useState([]);

  const fetchOverview = async () => {
    if (!clusterId) return;
    try {
      const data = await monitorApi.resourceOverview(clusterId);
      setOverview(data);
    } catch (e) {
      message.error(e.message);
    }
  };

  const fetchComponentUsage = async () => {
    if (!clusterId) return;
    try {
      const data = await monitorApi.componentResources(clusterId);
      setComponentUsage(data || []);
    } catch (e) {}
  };

  useEffect(() => { fetchOverview(); fetchComponentUsage(); }, [clusterId]);

  const columns = [
    { title: '组件', dataIndex: 'component_name', key: 'name' },
    { title: 'CPU', dataIndex: 'cpu', key: 'cpu', render: (v) => `${v.toFixed(1)} cores` },
    { title: '内存', dataIndex: 'memory_mb', key: 'memory', render: (v) => `${v.toFixed(0)} MB` },
    { title: '磁盘', dataIndex: 'disk_gb', key: 'disk', render: (v) => `${v.toFixed(1)} GB` },
  ];

  return (
    <div>
      <Card title="资源监控" style={{ marginBottom: 16 }}>
        <Select style={{ width: 300 }} placeholder="选择集群ID" value={clusterId} onChange={setClusterId} />
      </Card>
      {overview && (
        <Row gutter={16} style={{ marginBottom: 16 }}>
          <Col span={6}><Card><Statistic title="CPU使用率" value={overview.cpu_pct} suffix="%" /></Card></Col>
          <Col span={6}><Card><Statistic title="内存使用率" value={overview.memory_pct} suffix="%" /></Card></Col>
          <Col span={6}><Card><Statistic title="磁盘使用率" value={overview.disk_pct} suffix="%" /></Card></Col>
          <Col span={6}><Card><Statistic title="网络使用率" value={overview.network_pct} suffix="%" /></Card></Col>
        </Row>
      )}
      <Card title="组件资源占用">
        <Table rowKey="component_name" dataSource={componentUsage} columns={columns} />
      </Card>
    </div>
  );
}