import { useState, useEffect } from 'react';
import { Card, List, Select, Button, Space, Tag, message } from 'antd';
import { visualizationApi } from '../../api';

export default function VisualizationPage() {
  const [clusterId, setClusterId] = useState('');
  const [uiList, setUiList] = useState([]);

  const fetchUIs = async () => {
    if (!clusterId) return;
    try {
      const data = await visualizationApi.list(clusterId);
      setUiList(data || []);
    } catch (e) {
      message.error(e.message);
    }
  };

  useEffect(() => { fetchUIs(); }, [clusterId]);

  const handleOpen = (url) => window.open(url, '_blank');

  return (
    <Card title="组件可视化">
      <Space style={{ marginBottom: 16 }}>
        <Select style={{ width: 300 }} placeholder="选择集群ID" value={clusterId} onChange={setClusterId} />
        <Button onClick={fetchUIs}>刷新</Button>
      </Space>
      <List
        dataSource={uiList}
        renderItem={(item) => (
          <List.Item actions={[
            <Button type="link" onClick={() => handleOpen(item.url)}>打开管理界面</Button>,
          ]}>
            <List.Item.Meta title={item.component_name} description={item.description || item.url} />
          </List.Item>
        )}
      />
    </Card>
  );
}