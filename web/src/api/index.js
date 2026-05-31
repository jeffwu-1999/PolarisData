import axios from 'axios';

const api = axios.create({
  baseURL: '/api',
  timeout: 30000,
});

api.interceptors.response.use(
  (res) => {
    if (res.data.success) {
      return res.data.data;
    }
    throw new Error(res.data.error || 'Unknown error');
  },
  (err) => {
    throw new Error(err.response?.data?.error || err.message);
  },
);

export const clusterApi = {
  list: (page = 1, pageSize = 20) => api.get('/clusters', { params: { page, page_size: pageSize } }),
  get: (id) => api.get(`/clusters/${id}`),
  create: (data) => api.post('/clusters', data),
  update: (id, data) => api.put(`/clusters/${id}`, data),
  delete: (id) => api.delete(`/clusters/${id}`),
  addNode: (clusterId, data) => api.post(`/clusters/${clusterId}/nodes`, data),
  removeNode: (clusterId, nodeId, data) => api.delete(`/clusters/${clusterId}/nodes/${nodeId}`, { data }),
  startComponent: (clusterId, data) => api.post(`/clusters/${clusterId}/components/start`, data),
  stopComponent: (clusterId, data) => api.post(`/clusters/${clusterId}/components/stop`, data),
  restartComponent: (clusterId, data) => api.post(`/clusters/${clusterId}/components/restart`, data),
  scaleComponent: (clusterId, data) => api.post(`/clusters/${clusterId}/components/scale`, data),
  getComponentStatus: (clusterId, name) => api.get(`/clusters/${clusterId}/components/${name}/status`),
};

export const deployApi = {
  deploy: (clusterId, data) => api.post(`/v1/deploy/${clusterId}`, data),
  status: (clusterId) => api.get(`/v1/deploy/${clusterId}/status`),
  versions: () => api.get('/v1/deploy/versions'),
};

export const monitorApi = {
  health: (clusterId) => api.get(`/v1/monitor/${clusterId}/health`),
  componentHealth: (clusterId, name) => api.get(`/v1/monitor/${clusterId}/health/${name}`),
  metrics: (clusterId, name) => api.get(`/v1/monitor/${clusterId}/metrics/${name}`),
  processes: (clusterId, name) => api.get(`/v1/monitor/${clusterId}/processes/${name}`),
  resourceOverview: (clusterId) => api.get(`/monitor/resource/overview/${clusterId}`),
  nodeResource: (clusterId, nodeId) => api.get(`/monitor/resource/node/${clusterId}/${nodeId}`),
  resourceHistory: (clusterId, params) => api.get(`/monitor/resource/history/${clusterId}`, { params }),
  componentResources: (clusterId) => api.get(`/monitor/resource/components/${clusterId}`),
};

export const configApi = {
  get: (clusterId, component, file, nodeId) => api.get(`/v1/config/${clusterId}/${component}/${file}`, { params: { node_id: nodeId } }),
  modify: (clusterId, component, file, data) => api.post(`/v1/config/${clusterId}/${component}/${file}`, data),
  versions: (clusterId, component, file, page, pageSize) => api.get(`/v1/config/${clusterId}/${component}/${file}/versions`, { params: { page, page_size: pageSize } }),
  compare: (clusterId, component, file, v1, v2) => api.get(`/v1/config/${clusterId}/${component}/${file}/compare`, { params: { v1, v2 } }),
  rollback: (clusterId, component, file, versionNum) => api.post(`/v1/config/${clusterId}/${component}/${file}/rollback/${versionNum}`),
  rollout: (clusterId, configVersionId, data) => api.post(`/v1/config/${clusterId}/${configVersionId}/rollout`, data),
};

export const visualizationApi = {
  register: (clusterId, data) => api.post(`/v1/clusters/${clusterId}/visualization/ui`, data),
  list: (clusterId) => api.get(`/v1/clusters/${clusterId}/visualization/ui`),
  embedded: (clusterId, component) => api.get(`/v1/clusters/${clusterId}/visualization/embedded/${component}`),
};

export const alertApi = {
  createRule: (data) => api.post('/v1/alerts/rules', data),
  getRules: (clusterId, page, pageSize) => api.get(`/v1/alerts/rules/${clusterId}`, { params: { page, page_size: pageSize } }),
  updateRule: (ruleId, data) => api.put(`/v1/alerts/rules/${ruleId}`, data),
  deleteRule: (ruleId) => api.delete(`/v1/alerts/rules/${ruleId}`),
  history: (clusterId, page, pageSize) => api.get(`/v1/alerts/history/${clusterId}`, { params: { page, page_size: pageSize } }),
  acknowledge: (alertId, data) => api.post(`/v1/alerts/history/${alertId}/ack`, data),
  silence: (alertId, data) => api.post(`/v1/alerts/history/${alertId}/silence`, data),
  createChannel: (data) => api.post('/v1/alerts/channels', data),
  getChannels: (clusterId) => api.get(`/v1/alerts/channels/${clusterId}`),
  testChannel: (channelId) => api.post(`/v1/alerts/channels/${channelId}/test`),
  correlation: (clusterId) => api.post(`/v1/alerts/correlation/${clusterId}`),
};

export const logApi = {
  search: (params) => api.get('/v1/logs', { params }),
  get: (id) => api.get(`/v1/logs/${id}`),
};

export const healthApi = {
  check: () => api.get('/v1/health'),
  registry: () => api.get('/v1/registry'),
};

export const bootstrapApi = {
  localDiscovery: () => api.get('/v1/bootstrap/local-discovery'),
  sshCheck: (hosts) => api.post('/v1/bootstrap/ssh-check', { hosts }),
  connectivity: (kubeconfig) => api.post('/v1/bootstrap/connectivity', { kubeconfig }),
  dump: () => api.get('/v1/bootstrap/dump'),
  seed: (data) => api.post('/v1/bootstrap/seed', data),
  shutdown: (mode) => api.post('/v1/bootstrap/shutdown', { mode }),
  agentReport: (data) => api.post('/v1/bootstrap/agent/report', data),
};