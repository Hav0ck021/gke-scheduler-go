package services

import (
	"context"
	"fmt"
	"gke-scheduler/config"
	"log"

	apiv1 "cloud.google.com/go/container/apiv1"
	containerpb "cloud.google.com/go/container/apiv1/containerpb"
)

type standardScale struct {
	Client *apiv1.ClusterManagerClient
	Unit   config.NodePoolUnit
}

func NewStandardScaleService(client *apiv1.ClusterManagerClient, unit config.NodePoolUnit) ScaleService {
	return &standardScale{
		Client: client,
		Unit:   unit,
	}
}

func (std *standardScale) Scale(ctx context.Context, cluster config.ClusterUnit, count int32) error {
	log.Printf("scaling node pool: %s", std.Unit.Name)
	npFullName := cluster.FullName + fmt.Sprintf("/nodePools/%s", std.Unit.Name)

	_, err := std.Client.SetNodePoolAutoscaling(ctx, &containerpb.SetNodePoolAutoscalingRequest{
		Name: npFullName,
		Autoscaling: &containerpb.NodePoolAutoscaling{
			Enabled:      std.Unit.EnabledAutoscaling,
			MinNodeCount: count,
			MaxNodeCount: std.Unit.Max,
		},
	})
	if err != nil {
		return fmt.Errorf("error autoscaling config for node pool %s: %w", std.Unit.Name, err)
	}

	_, err = std.Client.SetNodePoolSize(ctx, &containerpb.SetNodePoolSizeRequest{
		Name:      npFullName,
		NodeCount: count,
	})
	if err != nil {
		return fmt.Errorf("error scaling node pool %s to %d: %w", std.Unit.Name, count, err)
	}

	log.Printf("Node pool %s started with %d nodes.", std.Unit.Name, count)

	return nil
}
