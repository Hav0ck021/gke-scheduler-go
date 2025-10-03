package services

import (
	"context"
	"fmt"
	"gke-scheduler/config"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

type autopilotParams struct {
	Client *kubernetes.Clientset
	Unit   config.WorkloadUnit
}

func NewAutopilotScaleService(client *kubernetes.Clientset, unit config.WorkloadUnit) ScaleService {
	return &autopilotParams{
		Client: client,
		Unit:   unit,
	}
}

func (auto *autopilotParams) Scale(ctx context.Context, cluster config.ClusterUnit, count int32) error {
	switch auto.Unit.Kind {
	case "Deployment":
		return auto.scaleDeployment(ctx, auto.Unit, count)
	case "StatefulSet":
		return auto.scaleStatefulSet(ctx, auto.Unit, count)
	case "ReplicaSet":
		return auto.scaleReplicaSet(ctx, auto.Unit, count)
	default:
		return fmt.Errorf("unknown resource type: %s", auto.Unit.Kind)
	}
}

func (auto *autopilotParams) scaleDeployment(ctx context.Context, unit config.WorkloadUnit, count int32) error {
	scale, err := auto.Client.AppsV1().
		Deployments(unit.Namespace).
		GetScale(ctx, unit.Name, metav1.GetOptions{})

	if err != nil {
		return fmt.Errorf("error to get scale object to deployment: %w", err)
	}

	scale.Spec.Replicas = count
	_, err = auto.Client.AppsV1().
		Deployments(unit.Namespace).
		UpdateScale(ctx, unit.Name, scale, metav1.UpdateOptions{})

	if err != nil {
		return fmt.Errorf("error to update scale object to deployment: %w", err)
	}

	return nil
}

func (auto *autopilotParams) scaleStatefulSet(ctx context.Context, unit config.WorkloadUnit, count int32) error {
	scale, err := auto.Client.AppsV1().
		StatefulSets(unit.Namespace).
		GetScale(ctx, unit.Name, metav1.GetOptions{})

	if err != nil {
		return fmt.Errorf("error to get scale object to statefulset: %w", err)
	}

	scale.Spec.Replicas = count
	_, err = auto.Client.AppsV1().
		StatefulSets(unit.Namespace).
		UpdateScale(ctx, unit.Name, scale, metav1.UpdateOptions{})

	if err != nil {
		return fmt.Errorf("error to update scale object to statefulset: %w", err)
	}

	return nil
}

func (auto *autopilotParams) scaleReplicaSet(ctx context.Context, unit config.WorkloadUnit, count int32) error {
	scale, err := auto.Client.AppsV1().
		ReplicaSets(unit.Namespace).
		GetScale(ctx, unit.Name, metav1.GetOptions{})

	if err != nil {
		return fmt.Errorf("erro ao obter o objeto de escala para o ReplicaSet %s/%s: %w", unit.Namespace, unit.Name, err)
	}

	scale.Spec.Replicas = count
	_, err = auto.Client.AppsV1().
		ReplicaSets(unit.Namespace).
		UpdateScale(ctx, unit.Name, scale, metav1.UpdateOptions{})

	if err != nil {
		return fmt.Errorf("erro ao atualizar o número de réplicas do ReplicaSet %s/%s: %w", unit.Namespace, unit.Name, err)
	}

	return nil
}
