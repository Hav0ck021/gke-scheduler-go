package clusters

import (
	"context"
	"fmt"
	"gke-scheduler/config"

	apiv1 "cloud.google.com/go/container/apiv1"
	"cloud.google.com/go/container/apiv1/containerpb"
)

type standardLister struct {
	Client  *apiv1.ClusterManagerClient
	Cluster config.ClusterUnit
}

func NewStandardListerService(client *apiv1.ClusterManagerClient, cluster *config.ClusterUnit) ClusterSaveConfigService {
	return &standardLister{
		Client:  client,
		Cluster: *cluster,
	}
}

func (std *standardLister) SaveConfigCluster(ctx context.Context, project string) (map[string]config.ClusterUnit, error) {
	req := &containerpb.ListClustersRequest{
		Parent: "projects/" + project + "/locations/-",
	}

	resp, err := std.Client.ListClusters(ctx, req)
	if err != nil {
		return nil, err
	}

	clusters := make(map[string]config.ClusterUnit)
	for _, cluster := range resp.Clusters {
		new_cluster := config.ClusterUnit{
			Location: cluster.Location,
			Name:     cluster.Name,
			FullName: fmt.Sprintf("projects/%s/locations/%s/clusters/%s", project, cluster.Location, cluster.Name),
			Type:     "standard",
		}

		new_cluster.NodePools[cluster.Name] = config.NodePoolUnit{}
		if err := std.SaveConfigWorkloads(ctx); err != nil {
			return nil, err
		}
		clusters[cluster.Name] = new_cluster
	}
	return clusters, nil
}

func (std *standardLister) SaveConfigWorkloads(ctx context.Context) error {
	req := &containerpb.GetClusterRequest{
		Name: std.Cluster.FullName,
	}

	resp, err := std.Client.GetCluster(ctx, req)
	if err != nil {
		return err
	}

	std.Cluster.NodePools = make(map[string]config.NodePoolUnit)
	for _, np := range resp.NodePools {
		isEnabled := np.Autoscaling.GetEnabled()
		std.Cluster.NodePools[np.Name] = config.NodePoolUnit{
			Name:               np.Name,
			EnabledAutoscaling: isEnabled,
			Current:            np.InitialNodeCount,
			Min:                np.Autoscaling.MinNodeCount,
			Max:                np.Autoscaling.MaxNodeCount,
		}
	}
	return nil
}
