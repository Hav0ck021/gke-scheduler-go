package client

import (
	"context"
	"encoding/base64"
	"fmt"

	apiv1 "cloud.google.com/go/container/apiv1"
	"golang.org/x/oauth2/google"
	container "google.golang.org/api/container/v1beta1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

func NewGKEClient(ctx context.Context) (*apiv1.ClusterManagerClient, error) {
	client, err := apiv1.NewClusterManagerClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("error creating new GKE client: %w", err)
	}
	return client, nil
}

func NewK8sClient(ctx context.Context, parent string) (*kubernetes.Clientset, error) {
	token, err := createAccessToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("error creating access token: %w", err)
	}

	endpoint, cert, err := createAuth(ctx, parent)
	if err != nil {
		return nil, fmt.Errorf("error creating auth: %w", err)
	}

	config, err := clientcmd.BuildConfigFromFlags(endpoint, "")
	if err != nil {
		return nil, fmt.Errorf("error building config with endpoint: %w", err)
	}
	config.BearerToken = token
	config.CAData = cert

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("error creating new k8s client: %w", err)
	}
	return clientset, nil
}

func createAccessToken(ctx context.Context) (string, error) {
	scopes := []string{
		"https://www.googleapis.com/auth/cloud-platform",
		"https://www.googleapis.com/auth/userinfo.email",
	}

	ts, err := google.DefaultTokenSource(ctx, scopes...)
	if err != nil {
		return "", fmt.Errorf("error getting new token source: %w", err)
	}

	token, err := ts.Token()
	if err != nil {
		return "", fmt.Errorf("error getting new token: %w", err)
	}
	return token.AccessToken, nil
}

func createAuth(ctx context.Context, parent string) (string, []byte, error) {
	svc, err := container.NewService(ctx)
	if err != nil {
		return "", nil, fmt.Errorf("error creating new GKE service: %w", err)
	}

	cluster, err := svc.Projects.Locations.Clusters.Get(parent).Context(ctx).Do()
	if err != nil {
		return "", nil, fmt.Errorf("error getting cluster info: %w", err)
	}

	cert, err := base64.StdEncoding.DecodeString(cluster.MasterAuth.ClusterCaCertificate)
	if err != nil {
		return "", nil, fmt.Errorf("error decoding cluster certificate: %w", err)
	}
	return cluster.Endpoint, cert, nil
}
