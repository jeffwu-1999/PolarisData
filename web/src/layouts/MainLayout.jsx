import { useState } from 'react';
import { Layout, Menu } from 'antd';
import {
  ClusterOutlined,
  CloudUploadOutlined,
  DashboardOutlined,
  MonitorOutlined,
  SettingOutlined,
  EyeOutlined,
  AlertOutlined,
  FileTextOutlined,
} from '@ant-design/icons';
import { Outlet, useNavigate, useLocation } from 'react-router-dom';

const { Sider, Content, Header } = Layout;

const menuItems = [
  { key: '/cluster', icon: <ClusterOutlined />, label: '集群管理' },
  { key: '/deploy', icon: <CloudUploadOutlined />, label: '一键部署' },
  { key: '/monitor', icon: <DashboardOutlined />, label: '组件监控' },
  { key: '/resource', icon: <MonitorOutlined />, label: '资源监控' },
  { key: '/config', icon: <SettingOutlined />, label: '配置管理' },
  { key: '/visualization', icon: <EyeOutlined />, label: '组件可视化' },
  { key: '/alert', icon: <AlertOutlined />, label: '告警管理' },
  { key: '/log', icon: <FileTextOutlined />, label: '日志查看' },
];

export default function MainLayout() {
  const [collapsed, setCollapsed] = useState(false);
  const navigate = useNavigate();
  const location = useLocation();

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Sider collapsible collapsed={collapsed} onCollapse={setCollapsed}>
        <div style={{ height: 32, margin: 16, color: '#fff', fontSize: collapsed ? 14 : 18, fontWeight: 'bold', textAlign: 'center' }}>
          {collapsed ? 'PD' : 'PolarisData'}
        </div>
        <Menu
          theme="dark"
          mode="inline"
          selectedKeys={[location.pathname]}
          items={menuItems}
          onClick={({ key }) => navigate(key)}
        />
      </Sider>
      <Layout>
        <Header style={{ background: '#fff', padding: '0 24px', fontSize: 16 }}>
          大数据运维管理平台
        </Header>
        <Content style={{ margin: 16, padding: 24, background: '#fff', borderRadius: 8 }}>
          <Outlet />
        </Content>
      </Layout>
    </Layout>
  );
}