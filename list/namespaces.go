package list

import (
	"context"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

type namespaceParams struct {
	Client   *kubernetes.Clientset
	Clusters []string
}

func NewNamespaceLister(client *kubernetes.Clientset, clusters []string) ListService {
	return &namespaceParams{
		Client:   client,
		Clusters: clusters,
	}
}

func (ns *namespaceParams) List(ctx context.Context) ([]string, error) {
	namespaces, err := ns.Client.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var names []string
	for _, n := range namespaces.Items {
		names = append(names, n.Name)
	}
	return names, nil
}
