package handler

import (
	"fmt"

	"github.com/jimaoka/aws-rdb-iac-console/internal/domain"
)

// CreateClusterRequest is the request body for creating a new cluster.
type CreateClusterRequest struct {
	Type       string                 `json:"type" validate:"required"`
	Identifier string                 `json:"identifier" validate:"required"`
	Params     map[string]interface{} `json:"params" validate:"required"`
}

// Validate checks if the request is valid for the given cluster type.
func (r *CreateClusterRequest) Validate() error {
	ct := domain.ClusterType(r.Type)
	if !ct.IsValid() {
		return fmt.Errorf("invalid cluster type: %s", r.Type)
	}

	if r.Identifier == "" {
		return fmt.Errorf("identifier is required")
	}

	if r.Params == nil {
		return fmt.Errorf("params is required")
	}

	// Type-specific required fields
	requiredFields := []string{"db_subnet_group_name", "engine_version"}

	switch ct {
	case domain.ClusterTypeAuroraMySQL:
		requiredFields = append(requiredFields, "db_cluster_instance_class")
	case domain.ClusterTypeRDSMySQLCluster:
		requiredFields = append(requiredFields, "db_cluster_instance_class", "allocated_storage")
	case domain.ClusterTypeRDSMySQLInstance:
		requiredFields = append(requiredFields, "instance_class", "allocated_storage")
	}

	for _, f := range requiredFields {
		if _, ok := r.Params[f]; !ok {
			return fmt.Errorf("params.%s is required for type %s", f, r.Type)
		}
	}

	return nil
}

// UpdateClusterRequest is the request body for updating cluster parameters.
type UpdateClusterRequest struct {
	Params map[string]interface{} `json:"params" validate:"required"`
}

func (r *UpdateClusterRequest) Validate() error {
	if r.Params == nil || len(r.Params) == 0 {
		return fmt.Errorf("params must contain at least one field to update")
	}
	return nil
}
