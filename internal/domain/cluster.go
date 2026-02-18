package domain

type ClusterType string

const (
	ClusterTypeAuroraMySQL      ClusterType = "aurora-mysql"
	ClusterTypeRDSMySQLCluster  ClusterType = "rds-mysql-cluster"
	ClusterTypeRDSMySQLInstance ClusterType = "rds-mysql-instance"
)

func (t ClusterType) IsValid() bool {
	switch t {
	case ClusterTypeAuroraMySQL, ClusterTypeRDSMySQLCluster, ClusterTypeRDSMySQLInstance:
		return true
	}
	return false
}

// ModulePath returns the relative module source path.
func (t ClusterType) ModulePath() string {
	return "../../modules/" + string(t)
}

// IdentifierKey returns the HCL attribute name used as the primary identifier.
func (t ClusterType) IdentifierKey() string {
	if t == ClusterTypeRDSMySQLInstance {
		return "db_identifier"
	}
	return "cluster_identifier"
}

// InstanceClassKey returns the HCL attribute name for instance class.
func (t ClusterType) InstanceClassKey() string {
	if t == ClusterTypeRDSMySQLInstance {
		return "instance_class"
	}
	return "db_cluster_instance_class"
}

// DirPath returns the directory path for a specific cluster in the repo.
func (t ClusterType) DirPath(identifier string) string {
	return string(t) + "/" + identifier
}

type ClusterSummary struct {
	Type       ClusterType `json:"type"`
	Identifier string      `json:"identifier"`
}

type ClusterDetail struct {
	Type       ClusterType            `json:"type"`
	Identifier string                 `json:"identifier"`
	Params     map[string]interface{} `json:"params"`
}
