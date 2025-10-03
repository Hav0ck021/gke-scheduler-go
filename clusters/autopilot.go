package clusters

import (
	"context"
	"gke-scheduler/config"

	container "google.golang.org/api/container/v1"
	"k8s.io/client-go/kubernetes"
)

type autopilotLister struct {
	Client  *kubernetes.Clientset
	Service *container.Service
	Cluster *config.ClusterUnit
}

func NewAutopilotListerService(clientset *kubernetes.Clientset, svc *container.Service, cluster *config.ClusterUnit) ClusterSaveConfigService {
	return &autopilotLister{
		Client:  clientset,
		Service: svc,
		Cluster: cluster,
	}
}

func (auto *autopilotLister) SaveConfigCluster(ctx context.Context, project string) (map[string]config.ClusterUnit, error) {
	// list, err := utils.List(ctx, project)
	// if err != nil {
	// 	return nil, err
	// }

	// clusters := make(map[string]config.ClusterUnit)
	// for _, cluster := range list {
	// 	if cluster.Autopilot == nil {
	// 		continue
	// 	}
	// 	new_cluster := config.ClusterUnit{
	// 		Location: cluster.Location,
	// 		Name:     cluster.Name,
	// 		FullName: fmt.Sprintf("projects/%s/locations/%s/clusters/%s", project, cluster.Location, cluster.Name),
	// 		Type:     "autopilot",
	// 	}
	// 	new_cluster.Workloads[] := config.Workloads{
	// 		Deployments:  make(map[string]config.WorkloadUnit),
	// 		StatefulSets: make(map[string]config.WorkloadUnit),
	// 		ReplicaSets:  make(map[string]config.WorkloadUnit),
	// 	}

	// 	clusters[cluster.Name] = new_cluster
	// }
	return nil, nil
}

func (auto *autopilotLister) SaveConfigWorkloads(ctx context.Context) error {
	// if auto.Cluster.Workloads == nil {
	// 	return fmt.Errorf("the cluster is not in autopilot config mode")
	// }

	// namespaces, err := ListNamespaces(auto.Client)
	// if err != nil {
	// 	return err
	// }

	// for _, namespace := range namespaces {
	// 	if err := auto.listDeployments(ctx, namespace); err != nil {
	// 		return err
	// 	}
	// 	if err := auto.listStatefulSets(ctx, namespace); err != nil {
	// 		return err
	// 	}
	// }
	return nil
}

// func (auto *autopilotLister) listDeployments(ctx context.Context, namespace string) error {
// 	deployments, err := auto.Client.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
// 	if err != nil {
// 		return err
// 	}

// 	for _, deployment := range deployments.Items {
// 		auto.Cluster.Workloads[namespace].Deployments := config.WorkloadUnit{
// 			Name:      deployment.Name,
// 			Namespace: deployment.Namespace,
// 			Count:     *deployment.Spec.Replicas,
// 			Kind:      "Deployment",
// 		}
// 		// Uncomment the following lines if you want to log each deployment added
// 		// slog.Info("Found deployment", slog.String("name", deployment.Name), slog.String("namespace", deployment.Namespace))
// 		// auto.Cluster.Workloads[deployment.Name] = config.WorkloadUnit{
// 		// 	Name:      deployment.Name,
// 		// 	Namespace: deployment.Namespace,
// 		// 	Count:     *deployment.Spec.Replicas,
// 		// 	Kind:      "Deployment",
// 		// }
// 	}
// 	return nil
// }

// func (auto *autopilotLister) listStatefulSets(ctx context.Context, namespace string) error {
// 	statefulsets, err := auto.Client.AppsV1().StatefulSets(namespace).List(ctx, metav1.ListOptions{})
// 	if err != nil {
// 		return err
// 	}

// 	for _, s := range statefulsets.Items {
// 		auto.Cluster.Workloads[s.Name] = config.WorkloadUnit{
// 			Name:      s.Name,
// 			Namespace: s.Namespace,
// 			Count:     *s.Spec.Replicas,
// 			Kind:      "StatefulSet",
// 		}
// 	}
// 	return nil
// }
