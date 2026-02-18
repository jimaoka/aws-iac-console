package hcl

import (
	"fmt"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/jimaoka/aws-rdb-iac-console/internal/domain"
	"github.com/zclconf/go-cty/cty"
)

// GenerateMainTF generates a main.tf file for the given cluster type and parameters.
func GenerateMainTF(clusterType domain.ClusterType, identifier string, params map[string]interface{}) ([]byte, error) {
	f := hclwrite.NewEmptyFile()
	body := f.Body()

	block := body.AppendNewBlock("module", []string{identifier})
	moduleBody := block.Body()

	moduleBody.SetAttributeValue("source", cty.StringVal(clusterType.ModulePath()))
	moduleBody.AppendNewline()

	switch clusterType {
	case domain.ClusterTypeAuroraMySQL:
		writeAuroraMySQLAttrs(moduleBody, identifier, params)
	case domain.ClusterTypeRDSMySQLCluster:
		writeRDSMySQLClusterAttrs(moduleBody, identifier, params)
	case domain.ClusterTypeRDSMySQLInstance:
		writeRDSMySQLInstanceAttrs(moduleBody, identifier, params)
	default:
		return nil, fmt.Errorf("unsupported cluster type: %s", clusterType)
	}

	return f.Bytes(), nil
}

// GenerateTerragruntHCL generates the standard terragrunt.hcl content.
func GenerateTerragruntHCL() []byte {
	f := hclwrite.NewEmptyFile()
	body := f.Body()

	block := body.AppendNewBlock("include", []string{"root"})
	includeBody := block.Body()

	// path = find_in_parent_folders("root.hcl")
	tokens := hclwrite.TokensForFunctionCall("find_in_parent_folders",
		hclwrite.TokensForValue(cty.StringVal("root.hcl")),
	)
	includeBody.SetAttributeRaw("path", tokens)

	return f.Bytes()
}

func writeAuroraMySQLAttrs(body *hclwrite.Body, identifier string, params map[string]interface{}) {
	body.SetAttributeValue("cluster_identifier", cty.StringVal(identifier))
	setStringAttr(body, "db_subnet_group_name", params)
	setVarRegion(body)
	setStringAttr(body, "db_cluster_instance_class", params)
	setStringAttr(body, "engine_version", params)
	setNumberAttr(body, "read_replica_count", params)
	setBoolAttr(body, "deletion_protection", params)
	body.AppendNewline()

	setNumberAttr(body, "backup_retention_period", params)
	setStringAttr(body, "preferred_backup_window", params)
	setStringAttr(body, "preferred_maintenance_window", params)
	setNumberAttr(body, "backtrack_window", params)
	body.AppendNewline()

	if v, ok := params["master_username"]; ok {
		body.SetAttributeValue("master_username", cty.StringVal(fmt.Sprintf("%v", v)))
	}
	if _, ok := params["skip_final_snapshot"]; ok {
		setBoolAttr(body, "skip_final_snapshot", params)
	}

	setDBParameters(body, params)
}

func writeRDSMySQLClusterAttrs(body *hclwrite.Body, identifier string, params map[string]interface{}) {
	body.SetAttributeValue("cluster_identifier", cty.StringVal(identifier))
	setStringAttr(body, "db_subnet_group_name", params)
	setVarRegion(body)
	setStringAttr(body, "db_cluster_instance_class", params)
	setStringAttr(body, "engine_version", params)
	setNumberAttr(body, "read_replica_count", params)
	setBoolAttr(body, "deletion_protection", params)
	body.AppendNewline()

	setStringAttr(body, "storage_type", params)
	setNumberAttr(body, "allocated_storage", params)
	if _, ok := params["iops"]; ok {
		setNumberAttr(body, "iops", params)
	}
	body.AppendNewline()

	setNumberAttr(body, "backup_retention_period", params)
	setStringAttr(body, "preferred_backup_window", params)
	setStringAttr(body, "preferred_maintenance_window", params)
	body.AppendNewline()

	if v, ok := params["master_username"]; ok {
		body.SetAttributeValue("master_username", cty.StringVal(fmt.Sprintf("%v", v)))
	}
	if _, ok := params["skip_final_snapshot"]; ok {
		setBoolAttr(body, "skip_final_snapshot", params)
	}

	setDBParameters(body, params)
}

func writeRDSMySQLInstanceAttrs(body *hclwrite.Body, identifier string, params map[string]interface{}) {
	body.SetAttributeValue("db_identifier", cty.StringVal(identifier))
	setStringAttr(body, "db_subnet_group_name", params)
	setVarRegion(body)
	setStringAttr(body, "instance_class", params)
	setStringAttr(body, "engine_version", params)
	setNumberAttr(body, "read_replica_count", params)
	setBoolAttr(body, "deletion_protection", params)
	body.AppendNewline()

	setStringAttr(body, "storage_type", params)
	setNumberAttr(body, "allocated_storage", params)
	if _, ok := params["iops"]; ok {
		setNumberAttr(body, "iops", params)
	}
	if _, ok := params["storage_throughput"]; ok {
		setNumberAttr(body, "storage_throughput", params)
	}
	body.AppendNewline()

	setNumberAttr(body, "backup_retention_period", params)
	setStringAttr(body, "preferred_backup_window", params)
	setStringAttr(body, "preferred_maintenance_window", params)
	body.AppendNewline()

	if v, ok := params["master_username"]; ok {
		body.SetAttributeValue("master_username", cty.StringVal(fmt.Sprintf("%v", v)))
	}
	if _, ok := params["skip_final_snapshot"]; ok {
		setBoolAttr(body, "skip_final_snapshot", params)
	}

	setDBParameters(body, params)
}

// setVarRegion sets region = var.aws_region using a traversal.
func setVarRegion(body *hclwrite.Body) {
	body.SetAttributeTraversal("region", hcl.Traversal{
		hcl.TraverseRoot{Name: "var"},
		hcl.TraverseAttr{Name: "aws_region"},
	})
}

// setStringAttr sets a string attribute from the params map.
func setStringAttr(body *hclwrite.Body, key string, params map[string]interface{}) {
	if v, ok := params[key]; ok {
		body.SetAttributeValue(key, cty.StringVal(fmt.Sprintf("%v", v)))
	}
}

// setNumberAttr sets a number attribute from the params map.
func setNumberAttr(body *hclwrite.Body, key string, params map[string]interface{}) {
	if v, ok := params[key]; ok {
		n, err := toFloat64(v)
		if err != nil {
			return
		}
		body.SetAttributeValue(key, cty.NumberIntVal(int64(n)))
	}
}

// setBoolAttr sets a boolean attribute from the params map.
func setBoolAttr(body *hclwrite.Body, key string, params map[string]interface{}) {
	if v, ok := params[key]; ok {
		b, isBool := v.(bool)
		if !isBool {
			return
		}
		body.SetAttributeValue(key, cty.BoolVal(b))
	}
}

// setDBParameters writes db_parameters = [] using raw tokens to avoid tolist([]).
func setDBParameters(body *hclwrite.Body, params map[string]interface{}) {
	if dbParams, ok := params["db_parameters"]; ok {
		if arr, isArr := dbParams.([]interface{}); isArr && len(arr) > 0 {
			// TODO: support non-empty db_parameters
			body.SetAttributeRaw("db_parameters", tokensForEmptyList())
			return
		}
	}
	body.SetAttributeRaw("db_parameters", tokensForEmptyList())
}

// tokensForEmptyList returns HCL tokens for `[]` (without trailing newline,
// as hclwrite adds its own newline after each attribute).
func tokensForEmptyList() hclwrite.Tokens {
	return hclwrite.Tokens{
		{Type: hclsyntax.TokenOBrack, Bytes: []byte("[")},
		{Type: hclsyntax.TokenCBrack, Bytes: []byte("]")},
	}
}

func toFloat64(v interface{}) (float64, error) {
	switch n := v.(type) {
	case float64:
		return n, nil
	case float32:
		return float64(n), nil
	case int:
		return float64(n), nil
	case int64:
		return float64(n), nil
	case int32:
		return float64(n), nil
	default:
		return 0, fmt.Errorf("cannot convert %T to float64", v)
	}
}
