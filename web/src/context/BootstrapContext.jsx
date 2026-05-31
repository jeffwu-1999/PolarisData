import { createContext, useContext, useState } from 'react';

const BootstrapContext = createContext(null);

export function BootstrapProvider({ children }) {
  const [state, setState] = useState({
    connectionMode: 'local',
    kubeconfig: '',
    connectivityResult: null,
    localDiscoveryResult: null,
    sshCheckResult: null,
    hostList: [],
    cluster: null,
    config: {
      namespace: 'polarisdata',
      components: {
        starrocks: { feReplicas: 1, beReplicas: 3 },
        flink: { taskManagerReplicas: 2 },
        hdfs: { dataNodeCount: 3 },
        spark: { replicas: 1 },
      },
    },
    deployStatus: null,
    handoverMode: null,
    inClusterURL: '',
  });

  const update = (partial) => setState((prev) => ({ ...prev, ...partial }));

  return (
    <BootstrapContext.Provider value={{ state, update }}>
      {children}
    </BootstrapContext.Provider>
  );
}

export function useBootstrap() {
  return useContext(BootstrapContext);
}