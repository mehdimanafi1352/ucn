package task

import "testing"

func TestComputeIDBindsTaskTypeAndDeadline(t *testing.T) {
	commitment := [32]byte{1, 2, 3}
	creator := []byte("creator-public-key")
	base := ComputeID(TaskTypeMatMul, commitment, creator, 100, 200, "payload")
	if changed := ComputeID(TaskTypeMatMul, commitment, creator, 100, 201, "payload"); changed == base {
		t.Fatal("deadline change did not change task ID")
	}
	if changed := ComputeID(TaskTypeAIInference, commitment, creator, 100, 200, "payload"); changed == base {
		t.Fatal("task type change did not change task ID")
	}
}
