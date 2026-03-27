package errors

import "testing"

func TestModuleOperationLogCode(t *testing.T) {
	if ModuleOperationLog != 39 {
		t.Fatalf("ModuleOperationLog = %d, want 39", ModuleOperationLog)
	}
}
