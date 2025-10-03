package services

import (
	"context"
	"gke-scheduler/config"
)

type ScaleService interface {
	Scale(ctx context.Context, cluster config.ClusterUnit, count int32) error
}
