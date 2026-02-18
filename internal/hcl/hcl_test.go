package hcl

import (
	"os"
	"strings"
	"testing"

	"github.com/jimaoka/aws-rdb-iac-console/internal/domain"
)

func TestGenerateAndParseAuroraMySQL(t *testing.T) {
	params := map[string]interface{}{
		"db_subnet_group_name":         "shared-dev-rds-db-subnet-group",
		"db_cluster_instance_class":    "db.t4g.medium",
		"engine_version":               "8.0.mysql_aurora.3.10.3",
		"read_replica_count":           1,
		"deletion_protection":          false,
		"backup_retention_period":      1,
		"preferred_backup_window":      "18:00-19:00",
		"preferred_maintenance_window": "sun:19:00-sun:20:00",
		"backtrack_window":             0,
		"db_parameters":                []interface{}{},
	}

	generated, err := GenerateMainTF(domain.ClusterTypeAuroraMySQL, "aurora-test001", params)
	if err != nil {
		t.Fatalf("GenerateMainTF failed: %v", err)
	}

	expected, err := os.ReadFile("../../testdata/aurora-mysql/main.tf")
	if err != nil {
		t.Fatalf("failed to read testdata: %v", err)
	}

	if normalizeHCL(string(generated)) != normalizeHCL(string(expected)) {
		t.Errorf("generated HCL does not match expected.\n--- generated ---\n%s\n--- expected ---\n%s", generated, expected)
	}

	// Round-trip: parse generated HCL back
	result, err := ParseMainTF(generated, domain.ClusterTypeAuroraMySQL)
	if err != nil {
		t.Fatalf("ParseMainTF failed: %v", err)
	}

	if result.ModuleName != "aurora-test001" {
		t.Errorf("expected module name aurora-test001, got %s", result.ModuleName)
	}

	assertParamString(t, result.Params, "cluster_identifier", "aurora-test001")
	assertParamString(t, result.Params, "engine_version", "8.0.mysql_aurora.3.10.3")
	assertParamBool(t, result.Params, "deletion_protection", false)
	assertParamNumber(t, result.Params, "read_replica_count", 1)
}

func TestGenerateAndParseRDSMySQLCluster(t *testing.T) {
	params := map[string]interface{}{
		"db_subnet_group_name":         "shared-dev-rds-db-subnet-group",
		"db_cluster_instance_class":    "db.m6gd.large",
		"engine_version":               "8.4.8",
		"read_replica_count":           0,
		"deletion_protection":          false,
		"storage_type":                 "gp3",
		"allocated_storage":            20,
		"backup_retention_period":      1,
		"preferred_backup_window":      "18:00-19:00",
		"preferred_maintenance_window": "sun:19:00-sun:20:00",
		"db_parameters":                []interface{}{},
	}

	generated, err := GenerateMainTF(domain.ClusterTypeRDSMySQLCluster, "rds-cluster-test001", params)
	if err != nil {
		t.Fatalf("GenerateMainTF failed: %v", err)
	}

	expected, err := os.ReadFile("../../testdata/rds-mysql-cluster/main.tf")
	if err != nil {
		t.Fatalf("failed to read testdata: %v", err)
	}

	if normalizeHCL(string(generated)) != normalizeHCL(string(expected)) {
		t.Errorf("generated HCL does not match expected.\n--- generated ---\n%s\n--- expected ---\n%s", generated, expected)
	}
}

func TestGenerateAndParseRDSMySQLInstance(t *testing.T) {
	params := map[string]interface{}{
		"db_subnet_group_name":         "shared-dev-rds-db-subnet-group",
		"instance_class":               "db.t4g.medium",
		"engine_version":               "8.4.8",
		"read_replica_count":           3,
		"deletion_protection":          false,
		"storage_type":                 "gp2",
		"allocated_storage":            20,
		"backup_retention_period":      1,
		"preferred_backup_window":      "18:00-19:00",
		"preferred_maintenance_window": "sun:19:00-sun:20:00",
		"db_parameters":                []interface{}{},
	}

	generated, err := GenerateMainTF(domain.ClusterTypeRDSMySQLInstance, "rds-instance-test001", params)
	if err != nil {
		t.Fatalf("GenerateMainTF failed: %v", err)
	}

	expected, err := os.ReadFile("../../testdata/rds-mysql-instance/main.tf")
	if err != nil {
		t.Fatalf("failed to read testdata: %v", err)
	}

	if normalizeHCL(string(generated)) != normalizeHCL(string(expected)) {
		t.Errorf("generated HCL does not match expected.\n--- generated ---\n%s\n--- expected ---\n%s", generated, expected)
	}
}

func TestParseExistingMainTF(t *testing.T) {
	src, err := os.ReadFile("../../testdata/aurora-mysql/main.tf")
	if err != nil {
		t.Fatalf("failed to read testdata: %v", err)
	}

	result, err := ParseMainTF(src, domain.ClusterTypeAuroraMySQL)
	if err != nil {
		t.Fatalf("ParseMainTF failed: %v", err)
	}

	if result.ModuleName != "aurora-test001" {
		t.Errorf("expected module name aurora-test001, got %s", result.ModuleName)
	}

	assertParamString(t, result.Params, "cluster_identifier", "aurora-test001")
	assertParamString(t, result.Params, "db_subnet_group_name", "shared-dev-rds-db-subnet-group")
	assertParamString(t, result.Params, "region", "var.aws_region")
	assertParamString(t, result.Params, "db_cluster_instance_class", "db.t4g.medium")
	assertParamNumber(t, result.Params, "read_replica_count", 1)
	assertParamBool(t, result.Params, "deletion_protection", false)
	assertParamNumber(t, result.Params, "backup_retention_period", 1)
	assertParamNumber(t, result.Params, "backtrack_window", 0)
}

func TestGenerateTerragruntHCL(t *testing.T) {
	generated := GenerateTerragruntHCL()
	genStr := string(generated)

	if !strings.Contains(genStr, `include "root"`) {
		t.Error("generated terragrunt.hcl should contain include \"root\" block")
	}
	if !strings.Contains(genStr, `find_in_parent_folders("root.hcl")`) {
		t.Error("generated terragrunt.hcl should contain find_in_parent_folders call")
	}
}

// normalizeHCL strips trailing whitespace from each line and trims the result.
func normalizeHCL(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func assertParamString(t *testing.T, params map[string]interface{}, key, expected string) {
	t.Helper()
	v, ok := params[key]
	if !ok {
		t.Errorf("param %q not found", key)
		return
	}
	s, ok := v.(string)
	if !ok {
		t.Errorf("param %q expected string, got %T: %v", key, v, v)
		return
	}
	if s != expected {
		t.Errorf("param %q expected %q, got %q", key, expected, s)
	}
}

func assertParamBool(t *testing.T, params map[string]interface{}, key string, expected bool) {
	t.Helper()
	v, ok := params[key]
	if !ok {
		t.Errorf("param %q not found", key)
		return
	}
	b, ok := v.(bool)
	if !ok {
		t.Errorf("param %q expected bool, got %T: %v", key, v, v)
		return
	}
	if b != expected {
		t.Errorf("param %q expected %v, got %v", key, expected, b)
	}
}

func assertParamNumber(t *testing.T, params map[string]interface{}, key string, expected int64) {
	t.Helper()
	v, ok := params[key]
	if !ok {
		t.Errorf("param %q not found", key)
		return
	}
	switch n := v.(type) {
	case int64:
		if n != expected {
			t.Errorf("param %q expected %d, got %d", key, expected, n)
		}
	case int:
		if int64(n) != expected {
			t.Errorf("param %q expected %d, got %d", key, expected, n)
		}
	case float64:
		if int64(n) != expected {
			t.Errorf("param %q expected %d, got %f", key, expected, n)
		}
	default:
		t.Errorf("param %q expected number, got %T: %v", key, v, v)
	}
}
