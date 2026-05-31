package bootstrap

import (
	"context"
	"fmt"
	"net"
	"time"
)

type SSHCheckRequest struct {
	Hosts []SSHHostEntry `json:"hosts"`
}

type SSHHostEntry struct {
	Hostname string `json:"hostname"`
	IP       string `json:"ip"`
	SSHUser  string `json:"ssh_user"`
	SSHPort  int    `json:"ssh_port"`
}

type SSHCheckHostResult struct {
	IP        string `json:"ip"`
	Hostname  string `json:"hostname"`
	Reachable bool   `json:"reachable"`
	Error     string `json:"error,omitempty"`
}

type SSHCheckResult struct {
	Hosts []SSHCheckHostResult `json:"hosts"`
}

func SSHConnectivityCheck(ctx context.Context, req SSHCheckRequest) SSHCheckResult {
	result := SSHCheckResult{}

	for _, host := range req.Hosts {
		hostResult := SSHCheckHostResult{
			IP:       host.IP,
			Hostname: host.Hostname,
		}

		port := host.SSHPort
		if port == 0 {
			port = 22
		}

		addr := fmt.Sprintf("%s:%d", host.IP, port)
		dialer := net.Dialer{Timeout: 5 * time.Second}
		conn, err := dialer.DialContext(ctx, "tcp", addr)
		if err != nil {
			hostResult.Reachable = false
			hostResult.Error = fmt.Sprintf("SSH port unreachable: %v", err)
		} else {
			conn.Close()
			hostResult.Reachable = true
		}

		result.Hosts = append(result.Hosts, hostResult)
	}

	return result
}