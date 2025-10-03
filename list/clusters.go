package list

import (
	"context"
	"fmt"

	container "google.golang.org/api/container/v1"
)

type listParams struct {
	Service *container.Service
	Project string
}

func NewClusterLister(client *container.Service, project string) ListService {
	return &listParams{
		Service: client,
		Project: project,
	}
}

func (clr *listParams) List(ctx context.Context) ([]string, error) {
	parent := fmt.Sprintf("projects/%s/locations/-", clr.Project)
	resp, err := clr.Service.Projects.Locations.Clusters.List(parent).Context(ctx).Do()
	if err != nil {
		return nil, err
	}

	clusters := resp.Clusters
	if clusters == nil {
		return nil, nil
	}
	var clusterNames []string
	for _, c := range clusters {
		clusterNames = append(clusterNames, c.Name)
	}
	return clusterNames, nil
}
