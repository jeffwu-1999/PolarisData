import { useState } from 'react';
import { Card, Input, Select, DatePicker, Button, Table, Tag, Space, message } from 'antd';
import { logApi } from '../../api';

export default function LogPage() {
  const [logs, setLogs] = useState([]);
  const [loading, setLoading] = useState(false);
  const [params, setParams] = useState({ cluster_id: '', component: '', node: '', keyword: '' });

  const handleSearch = async () => {
    setLoading(true);
    try {
      const data = await logApi.search(params);
      setLogs(data?.items || []);
    } catch (e) {
      message.error(e.message);
    }
    setLoading(false);
  };

  const levelColors = { ERROR: 'red', WARN: 'orange', INFO: 'blue', DEBUG: 'gray' };

  const columns = [
    { title: '时间', dataIndex: 'timestamp', key: 'timestamp', render: (v) => new Date(v * 1000).toLocaleString() },
    { title: '级别', dataIndex: 'level', key: 'level', render: (v) => <Tag color={levelColors[v]}>{v}</Tag> },
    { title: '组件', dataIndex: 'component', key: 'component' },
    { title: '节点', dataIndex: 'node', key: 'node' },
    { title: '消息', dataIndex: 'message', key: 'message', ellipsis: true },
  ];

  return (
    <Card title="日志查看">
      <Space style={{ marginBottom: 16 }} wrap>
        <Input placeholder="集群ID" value={params.cluster_id} onChange={(e) => setParams({ ...params, cluster_id: e.target.value })} />
        <Select placeholder="组件" style={{ width: 150 }} value={params.component} onChange={(v) => setParams({ ...params, component: v })}
          options={[{ value: 'hdfs', label: 'HDFS' }, { value: 'spark', label: 'Spark' }, { value: 'flink', label: 'Flink' }, { value: 'starrocks', label: 'StarRocks' }]} />
        <Input placeholder="节点" value={params.node} onChange={(e) => setParams({ ...params, node: e.target.value })} />
        <Input placeholder="关键词" value={params.keyword} onChange={(e) => setParams({ ...params, keyword: e.target.value })} />
        <Button type="primary" onClick={handleSearch} loading={loading}>搜索</Button>
      </Space>
      <Table rowKey="id" dataSource={logs} columns={columns} loading={loading} />
    </Card>
  );
}