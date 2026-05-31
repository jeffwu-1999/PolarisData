import { useState } from 'react';
import { Card, Select, Input, Button, Tabs, Table, Space, message } from 'antd';
import { configApi } from '../../api';

export default function ConfigPage() {
  const [clusterId, setClusterId] = useState('');
  const [component, setComponent] = useState('');
  const [fileName, setFileName] = useState('hdfs-site.xml');
  const [content, setContent] = useState('');

  const componentOptions = [
    { value: 'hdfs', label: 'HDFS' },
    { value: 'spark', label: 'Spark' },
    { value: 'flink', label: 'Flink' },
    { value: 'starrocks', label: 'StarRocks' },
  ];

  const fileOptions = [
    { value: 'hdfs-site.xml', label: 'hdfs-site.xml' },
    { value: 'core-site.xml', label: 'core-site.xml' },
    { value: 'spark-defaults.conf', label: 'spark-defaults.conf' },
    { value: 'flink-conf.yaml', label: 'flink-conf.yaml' },
    { value: 'fe.conf', label: 'fe.conf (StarRocks)' },
    { value: 'be.conf', label: 'be.conf (StarRocks)' },
  ];

  const fetchConfig = async () => {
    if (!clusterId || !component || !fileName) { message.error('请填写所有字段'); return; }
    try {
      const data = await configApi.get(clusterId, component, fileName);
      setContent(typeof data === 'string' ? data : JSON.stringify(data));
    } catch (e) {
      message.error(e.message);
    }
  };

  const handleModify = async () => {
    try {
      await configApi.modify(clusterId, component, fileName, { content, operator: 'admin' });
      message.success('配置已修改');
    } catch (e) {
      message.error(e.message);
    }
  };

  return (
    <Card title="配置管理">
      <Space style={{ marginBottom: 16 }}>
        <Select style={{ width: 200 }} placeholder="集群ID" value={clusterId} onChange={setClusterId} />
        <Select style={{ width: 200 }} placeholder="组件" options={componentOptions} value={component} onChange={setComponent} />
        <Select style={{ width: 200 }} placeholder="配置文件" options={fileOptions} value={fileName} onChange={setFileName} />
        <Button onClick={fetchConfig}>查看配置</Button>
      </Space>
      <Input.TextArea rows={15} value={content} onChange={(e) => setContent(e.target.value)} style={{ marginBottom: 16 }} />
      <Space>
        <Button type="primary" onClick={handleModify}>保存修改</Button>
      </Space>
    </Card>
  );
}