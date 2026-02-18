package hcl

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/jimaoka/aws-rdb-iac-console/internal/domain"
)

// ParseResult holds the parsed module information from a main.tf file.
type ParseResult struct {
	ModuleName string
	Params     map[string]interface{}
}

// ParseMainTF parses a main.tf file and extracts module attributes.
func ParseMainTF(src []byte, clusterType domain.ClusterType) (*ParseResult, error) {
	f, diags := hclwrite.ParseConfig(src, "main.tf", hcl.Pos{Line: 1, Column: 1})
	if diags.HasErrors() {
		return nil, fmt.Errorf("failed to parse HCL: %s", diags.Error())
	}

	body := f.Body()
	blocks := body.Blocks()
	if len(blocks) == 0 {
		return nil, fmt.Errorf("no blocks found in main.tf")
	}

	var moduleBlock *hclwrite.Block
	for _, b := range blocks {
		if b.Type() == "module" {
			moduleBlock = b
			break
		}
	}
	if moduleBlock == nil {
		return nil, fmt.Errorf("no module block found in main.tf")
	}

	labels := moduleBlock.Labels()
	if len(labels) == 0 {
		return nil, fmt.Errorf("module block has no labels")
	}

	result := &ParseResult{
		ModuleName: labels[0],
		Params:     make(map[string]interface{}),
	}

	moduleBody := moduleBlock.Body()
	for name, attr := range moduleBody.Attributes() {
		if name == "source" {
			continue
		}
		val := parseAttributeValue(attr.Expr().BuildTokens(nil))
		result.Params[name] = val
	}

	return result, nil
}

// parseAttributeValue infers the value from expression tokens.
func parseAttributeValue(tokens hclwrite.Tokens) interface{} {
	// Collect non-whitespace tokens
	var meaningful []hclwrite.Token
	for _, t := range tokens {
		if t.Type != hclsyntax.TokenNewline && t.Type != hclsyntax.TokenComment {
			meaningful = append(meaningful, *t)
		}
	}

	if len(meaningful) == 0 {
		return ""
	}

	// Check for traversal (var.xxx)
	raw := strings.TrimSpace(tokensToString(tokens))

	if strings.HasPrefix(raw, "var.") {
		return raw
	}

	// Check for empty list []
	if raw == "[]" {
		return []interface{}{}
	}

	// Check for boolean
	if raw == "true" {
		return true
	}
	if raw == "false" {
		return false
	}

	// Check for quoted string
	if strings.HasPrefix(raw, "\"") && strings.HasSuffix(raw, "\"") {
		return strings.Trim(raw, "\"")
	}

	// Check for number
	if n, err := strconv.ParseInt(raw, 10, 64); err == nil {
		return n
	}
	if n, err := strconv.ParseFloat(raw, 64); err == nil {
		return n
	}

	return raw
}

func tokensToString(tokens hclwrite.Tokens) string {
	var sb strings.Builder
	for _, t := range tokens {
		sb.Write(t.Bytes)
	}
	return sb.String()
}
