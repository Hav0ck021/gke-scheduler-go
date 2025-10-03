package config

import (
	"encoding/json"
	"log/slog"
	"os"
)

type Config struct {
	Project  string                 `json:"project"`
	Clusters map[string]ClusterUnit `json:"clusters"`
}

type ClusterUnit struct {
	Location  string                  `json:"location"`
	Name      string                  `json:"cluster"`
	FullName  string                  `json:"fullName"`
	Type      string                  `json:"type"`
	NodePools map[string]NodePoolUnit `json:"nodePools,omitempty"`
	Workloads map[string]Workloads    `json:"workloads,omitempty"`
}

type NodePoolUnit struct {
	Name               string `json:"name"`
	Min                int32  `json:"min"`
	Max                int32  `json:"max"`
	Current            int32  `json:"current,omitempty"`
	EnabledAutoscaling bool   `json:"enabledAutoscaling"`
}

type Workloads struct {
	Deployments  map[string]WorkloadUnit `json:"deployments,omitempty"`
	StatefulSets map[string]WorkloadUnit `json:"statefulSets,omitempty"`
	ReplicaSets  map[string]WorkloadUnit `json:"replicas,omitempty"`
}

type WorkloadUnit struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Count     int32  `json:"count"`
	Kind      string `json:"kind"`
}

func NewConfig(project string) *Config {
	return &Config{
		Project:  project,
		Clusters: make(map[string]ClusterUnit),
	}
}

func (cfg *Config) Write(path string) error {
	config, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	err = os.WriteFile(path, config, 0644)
	if err != nil {
		return err
	}

	return nil
}

func (cfg *Config) Search(path, clusterName string) (ClusterUnit, error) {
	clusters, err := cfg.Load(path)
	if err != nil {
		return ClusterUnit{}, err
	}

	cluster, ok := clusters[clusterName]
	if !ok {
		return ClusterUnit{}, err
	}
	return cluster, nil
}

func (cfg *Config) Update(path string) error {

	return nil
}

func (cfg *Config) Load(path string) (map[string]ClusterUnit, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		slog.Info("Config file is been creating.")
		err := os.WriteFile(path, []byte("{}"), 0644)
		if err != nil {
			// slog.Error("Error creating config file.", err)
			return nil, err
		}
	}

	file, err := os.OpenFile(path, os.O_RDWR, 0644)
	if err != nil {
		// slog.Error("Error opening config file.", err)
		return nil, err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	err = decoder.Decode(&cfg)
	if err != nil {
		return nil, err
	}

	return cfg.Clusters, nil
}
