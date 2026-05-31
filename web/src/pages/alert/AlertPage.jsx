import { useState, useEffect } from 'react';
import { Card, Table, Select, Button, Tag, Space, Modal, Form, Input, InputNumber, message } from 'antd';
import { alertApi } from '../../api';

export default function AlertPage() {
  const [clusterId, setClusterId] = useState('');
  const [rules, setRules] = useState([]);
  const [history, setHistory] = useState([]);
  const [channels, setChannels] = useState([]);
  const [createRuleModal, setCreateRuleModal] = useState(false);
  const [form] = Form.useForm();

  const fetchRules = async () => {
    if (!clusterId) return;
    try { setRules(await alertApi.getRules(clusterId)); } catch (e) { message.error(e.message); }
  };

  const fetchHistory = async () => {
    if (!clusterId) return;
    try { setHistory(await alertApi.history(clusterId)); } catch (e) {}
  };

  const fetchChannels = async () => {
    if (!clusterId) return;
    try { setChannels(await alertApi.getChannels(clusterId)); } catch (e) {}
  };

  useEffect(() => { fetchRules(); fetchHistory(); fetchChannels(); }, [clusterId]);

  const severityColors = { critical: 'red', warning: 'orange', info: 'blue' };

  const ruleColumns = [
    { title: '名称', dataIndex: 'name', key: 'name' },
    { title: '类型', dataIndex: 'rule_type', key: 'rule_type' },
    { title: '条件', dataIndex: 'condition', key: 'condition' },
    { title: '级别', dataIndex: 'severity', key: 'severity', render: (s) => <Tag color={severityColors[s]}>{s}</Tag> },
    { title: '状态', dataIndex: 'enabled', key: 'enabled', render: (v) => <Tag color={v ? 'green' : 'gray'}>{v ? '启用' : '禁用'}</Tag> },
  ];

  const historyColumns = [
    { title: '级别', dataIndex: 'severity', key: 'severity', render: (s) => <Tag color={severityColors[s]}>{s}</Tag> },
    { title: '消息', dataIndex: 'message', key: 'message' },
    { title: '状态', dataIndex: 'status', key: 'status', render: (s) => <Tag color={s === 'firing' ? 'red' : s === 'acknowledged' ? 'green' : 'gray'}>{s}</Tag> },
  ];

  return (
    <div>
      <Card title="告警管理" style={{ marginBottom: 16 }}>
        <Space>
          <Select style={{ width: 300 }} placeholder="选择集群ID" value={clusterId} onChange={setClusterId} />
          <Button onClick={() => { fetchRules(); fetchHistory(); fetchChannels(); }}>刷新</Button>
          <Button type="primary" onClick={() => setCreateRuleModal(true)}>创建告警规则</Button>
        </Space>
      </Card>
      <Card title="告警规则" style={{ marginBottom: 16 }}>
        <Table rowKey="id" dataSource={rules?.items || []} columns={ruleColumns} />
      </Card>
      <Card title="告警历史" style={{ marginBottom: 16 }}>
        <Table rowKey="id" dataSource={history?.items || []} columns={historyColumns} />
      </Card>
      <Card title="通知渠道">
        {channels && channels.map((ch) => <Tag key={ch.id}>{ch.name} ({ch.type})</Tag>)}
      </Card>
      <Modal title="创建告警规则" open={createRuleModal} onOk={() => { form.validateFields().then(async (v) => { try { await alertApi.createRule({ ...v, cluster_id: clusterId }); message.success('规则已创建'); setCreateRuleModal(false); } catch (e) { message.error(e.message); } }); }} onCancel={() => setCreateRuleModal(false)}>
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="规则名称" rules={[{ required: true }]}>
            <Input />
          </Form.Item>
          <Form.Item name="rule_type" label="规则类型" rules={[{ required: true }]}>
            <Select options={[{ value: 'threshold', label: '阈值' }, { value: 'component_status', label: '组件状态' }, { value: 'correlation', label: '关联告警' }]} />
          </Form.Item>
          <Form.Item name="condition" label="条件" rules={[{ required: true }]}>
            <Input />
          </Form.Item>
          <Form.Item name="threshold" label="阈值">
            <InputNumber />
          </Form.Item>
          <Form.Item name="severity" label="级别" initialValue="warning">
            <Select options={[{ value: 'critical', label: '严重' }, { value: 'warning', label: '警告' }, { value: 'info', label: '信息' }]} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}