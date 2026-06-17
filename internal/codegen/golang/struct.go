package golang

import (
	"strings"
)

// Helper to determine if a type should be a pointer
func isPointer(goType string) bool {
	return strings.HasPrefix(goType, "*")
}

// Logic to resolve the final type string for a struct field
func resolveFieldType(goType string, isNullable bool, forcePointer bool) string {
	if forcePointer && !isPointer(goType) {
		return "*" + goType
	}
	if isNullable && !isPointer(goType) {
		return "*" + goType
	}
	return goType
}