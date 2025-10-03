package clusters

import (
	"context"
	"gke-scheduler/config"
)

type ClusterSaveConfigService interface {
	SaveConfigCluster(ctx context.Context, project string) (map[string]config.ClusterUnit, error)
	SaveConfigWorkloads(ctx context.Context) error
}
