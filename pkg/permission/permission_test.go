package permission

import (
	"testing"
)

func TestRoleHierarchy(t *testing.T) {
	checker := &PermissionChecker{}

	tests := []struct {
		name         string
		userRole     UserRole
		requiredRole UserRole
		expected     bool
	}{
		{"Admin can access VIP content", RoleAdmin, RoleVIP, true},
		{"VIP can access registered content", RoleVIP, RoleRegistered, true},
		{"Guest cannot access VIP content", RoleGuest, RoleVIP, false},
		{"Registered cannot access VIP content", RoleRegistered, RoleVIP, false},
		{"Private tutor can access VIP content", RolePrivateTutor, RoleVIP, true},
		{"Same role should have access", RoleVIP, RoleVIP, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := checker.HasRole(tt.userRole, tt.requiredRole)
			if result != tt.expected {
				t.Errorf("HasRole(%v, %v) = %v, want %v", tt.userRole, tt.requiredRole, result, tt.expected)
			}
		})
	}
}

func TestRoleHierarchyLevels(t *testing.T) {
	expectedLevels := map[UserRole]int{
		RoleGuest:        0,
		RoleRegistered:   1,
		RoleVIP:          2,
		RolePrivateTutor: 3,
		RoleInstructor:   4,
		RoleAdmin:        5,
	}

	for role, expectedLevel := range expectedLevels {
		if level, exists := RoleHierarchy[role]; !exists || level != expectedLevel {
			t.Errorf("Role %v should have level %d, got %d (exists: %v)", role, expectedLevel, level, exists)
		}
	}
}
