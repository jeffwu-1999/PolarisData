import { Routes, Route, Navigate } from 'react-router-dom';
import MainLayout from './layouts/MainLayout';
import ClusterList from './pages/cluster/ClusterList';
import DeployPage from './pages/deploy/DeployPage';
import MonitorPage from './pages/monitor/MonitorPage';
import ResourcePage from './pages/resource/ResourcePage';
import ConfigPage from './pages/config/ConfigPage';
import VisualizationPage from './pages/visualization/VisualizationPage';
import AlertPage from './pages/alert/AlertPage';
import LogPage from './pages/log/LogPage';
import { BootstrapProvider } from './context/BootstrapContext';
import ConnectPage from './pages/bootstrap/ConnectPage';
import ConfigurePage from './pages/bootstrap/ConfigurePage';
import BootstrapDeployPage from './pages/bootstrap/DeployPage';
import HandoverPage from './pages/bootstrap/HandoverPage';

export default function App() {
  return (
    <BootstrapProvider>
      <Routes>
        <Route path="/bootstrap" element={<Navigate to="/bootstrap/connect" replace />} />
        <Route path="/bootstrap/connect" element={<ConnectPage />} />
        <Route path="/bootstrap/configure" element={<ConfigurePage />} />
        <Route path="/bootstrap/deploy" element={<BootstrapDeployPage />} />
        <Route path="/bootstrap/handover" element={<HandoverPage />} />
        <Route path="/" element={<MainLayout />}>
          <Route index element={<Navigate to="/cluster" replace />} />
          <Route path="cluster" element={<ClusterList />} />
          <Route path="deploy" element={<DeployPage />} />
          <Route path="monitor" element={<MonitorPage />} />
          <Route path="resource" element={<ResourcePage />} />
          <Route path="config" element={<ConfigPage />} />
          <Route path="visualization" element={<VisualizationPage />} />
          <Route path="alert" element={<AlertPage />} />
          <Route path="log" element={<LogPage />} />
        </Route>
      </Routes>
    </BootstrapProvider>
  );
}