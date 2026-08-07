package models

type DeployRequest struct {
	Service  string `json:"service"`
	Region   string `json:"region"`
	Replicas int    `json:"replicas"`
	Version  string `json:"version"`
}