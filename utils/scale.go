package utils

import (
	"context"
	"gke-scheduler/config"
	"log/slog"

	clt "gke-scheduler/client"
	"gke-scheduler/services"

	apiv1 "cloud.google.com/go/container/apiv1"
	"k8s.io/client-go/kubernetes"
)

type ActionType int

const (
	Start ActionType = iota
	Stop
)

func ScaleClusters(ctx context.Context, client *apiv1.ClusterManagerClient, clusters map[string]config.ClusterUnit, action ActionType) error {
	var func_err error
	for _, cluster := range clusters {
		switch cluster.Type {
		case "autopilot":
			clientset, err := clt.NewK8sClient(ctx, cluster.FullName)
			if err != nil {
				func_err = err
			}
			if err := ScaleWorkloads(ctx, action, clientset, cluster); err != nil {
				func_err = err
			}
		case "standard":
			if err := ScaleNodePools(ctx, client, cluster, action); err != nil {
				func_err = err
			}
		default:
			slog.Error("Unknown cluster type")
		}
	}
	return func_err
}

func GetNodeCount(np config.NodePoolUnit, action ActionType) int32 {
	if action == Stop {
		return 0
	}
	if np.EnabledAutoscaling {
		return np.Min
	}
	return np.Current
}

func ScaleNodePools(ctx context.Context, client *apiv1.ClusterManagerClient, cluster config.ClusterUnit, action ActionType) error {
	for _, np := range cluster.NodePools {
		count := GetNodeCount(np, action)
		scalerService := services.NewStandardScaleService(client, np)
		if err := scalerService.Scale(ctx, cluster, count); err != nil {
			return err
		}
	}
	return nil
}

func ScaleWorkloads(ctx context.Context, action ActionType, clientset *kubernetes.Clientset, cluster config.ClusterUnit) error {
	// workloads := map[string]config.Workloads{
	// 	"Deployments":  cluster.Workloads.Deployments,
	// 	"StatefulSets": cluster.Workloads.StatefulSets,
	// 	"ReplicaSet":   cluster.Workloads.ReplicaSet,
	// }

	// for _, resources := range workloads {
	// 	for _, resource := range resources {

	// 		count := int32(0)
	// 		if action == Start {
	// 			count = resource.Count
	// 		}

	// 		scalerService := services.NewAutopilotScaleService(clientset, resource)

	// 		if err := scalerService.Scale(ctx, cluster, count); err != nil {
	// 			return err
	// 		}
	// 	}
	// }
	return nil
}
