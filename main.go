package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"polarisdata/internal/starrocks"
	"polarisdata/pkg/plugin"
	"polarisdata/pkg/resource"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	kubeconfig := os.Getenv("KUBECONFIG")
	if kubeconfig == "" {
		kubeconfig = os.Getenv("HOME") + "/.kube/config"
	}

	values := &resource.Values{
		Namespace: os.Getenv("POLARIS_NAMESPACE"),
		Version:   os.Getenv("POLARIS_VERSION"),
		Replicas:  3,
	}

	if values.Namespace == "" {
		values.Namespace = "polarisdata"
	}
	if values.Version == "" {
		values.Version = "latest"
	}

	mgr, err := starrocks.NewManager(kubeconfig, values)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create starrocks manager: %v\n", err)
		os.Exit(1)
	}

	reg := plugin.NewRegistry()
	reg.MustRegister(mgr)

	fmt.Println("=== polarisdata - Cloud Native Component Manager ===")
	fmt.Printf("Registered components: %d\n", len(reg.List()))

	fmt.Println("\n>>> Installing StarRocks...")
	if err := mgr.Install(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "install failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(">>> Install complete!")

	status, err := mgr.GetStatus(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "get status failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Status: %s (Phase: %s)\n", status.Name, status.Phase)

	<-ctx.Done()
	fmt.Println("\nShutting down...")
}
