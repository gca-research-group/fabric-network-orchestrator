package validate

import (
	"fmt"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/spec"
	"strconv"
	"strings"
)

func minimumBinaryVersion(capabilities ...string) string {
	var strictest string
	for _, capability := range capabilities {
		if spec.CapabilityMap[capability] > spec.CapabilityMap[strictest] {
			strictest = capability
		}
	}
	return spec.MinBinaryVersion[strictest]
}

func validateBinary(version, minimum string) error {
	if version == "" {
		return nil
	}
	currentParts, err := parseVersion(version)
	if err != nil {
		return err
	}
	// Unsupported capabilities are reported by their own rules.
	if minimum == "" {
		return nil
	}
	minimumParts, err := parseVersion(minimum)
	if err != nil {
		return err
	}
	for i := 0; i < 3; i++ {
		if currentParts[i] > minimumParts[i] {
			return nil
		}
		if currentParts[i] < minimumParts[i] {
			return fmt.Errorf("version %s is lower than required %s", version, minimum)
		}
	}
	return nil
}

func parseVersion(version string) ([3]int, error) {
	var result [3]int
	invalid := func() ([3]int, error) {
		return result, fmt.Errorf("invalid binary version %q: expected one to three numeric components", version)
	}
	parts := strings.Split(version, ".")
	if len(parts) > 3 {
		return invalid()
	}
	for i, part := range parts {
		if part == "" {
			return invalid()
		}
		for _, c := range part {
			if c < '0' || c > '9' {
				return invalid()
			}
		}
		value, err := strconv.Atoi(part)
		if err != nil {
			return invalid()
		}
		result[i] = value
	}
	return result, nil
}
