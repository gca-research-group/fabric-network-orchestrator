package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/validate"
)

// JSON's default decoder keeps the last duplicate key. Check the original
// policy objects before decoding them into maps, where duplicates disappear.
func rejectDuplicateJSONPolicies(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := checkJSONValue(decoder, nil); err != nil {
		return err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return fmt.Errorf("unexpected trailing JSON data")
	}
	return nil
}

// checkJSONValue visits a scalar, object, or array while keeping its location.
func checkJSONValue(decoder *json.Decoder, path []string) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}

	switch token {
	case json.Delim('{'):
		return checkJSONObject(decoder, path)
	case json.Delim('['):
		return checkJSONArray(decoder, path)
	default:
		return nil // Scalars cannot contain duplicate keys.
	}
}

// Each object has its own set of keys; names can repeat in different groups.
func checkJSONObject(decoder *json.Decoder, path []string) error {
	seen := make(map[string]bool)
	policyObject := containsPolicyPath(path)
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return err
		}
		key := token.(string) // The JSON decoder requires object keys to be strings.
		if policyObject && seen[key] {
			return validate.PolicyViolation(validate.RulePolicyNameDuplicate, strings.Join(path, "."), fmt.Sprintf("duplicate policy key %q", key))
		}
		seen[key] = true
		if err := checkJSONValue(decoder, append(path, key)); err != nil {
			return err
		}
	}
	_, err := decoder.Token() // Consume the closing object delimiter.
	return err
}

func checkJSONArray(decoder *json.Decoder, path []string) error {
	for index := 0; decoder.More(); index++ {
		if err := checkJSONValue(decoder, append(path, fmt.Sprint(index))); err != nil {
			return err
		}
	}
	_, err := decoder.Token() // Consume the closing array delimiter.
	return err
}

// Match the policies property and everything inside it, including type/rule fields.
func containsPolicyPath(path []string) bool {
	for _, part := range path {
		if part == "policies" {
			return true
		}
	}
	return false
}
