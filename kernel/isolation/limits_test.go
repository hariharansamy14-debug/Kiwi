package isolation

import "testing"

func resetNamespaces() {
	for i := range namespaces {
		namespaces[i] = Namespace{}
	}
}

func TestNamespaceProcessLimit(t *testing.T) {
	resetNamespaces()
	if !CreateNamespace(1, Limits{MaxProcesses: 2, MaxOpenFiles: 4, MaxMemory: 1024}) {
		t.Fatal("CreateNamespace failed")
	}
	if !AddProcess(1, 10) || !AddProcess(1, 11) {
		t.Fatal("process add failed below limit")
	}
	if AddProcess(1, 12) {
		t.Fatal("process limit was not enforced")
	}
	if CountProcesses(1) != 2 {
		t.Fatalf("CountProcesses=%d, want 2", CountProcesses(1))
	}
	if !RemoveProcess(1, 10) {
		t.Fatal("RemoveProcess failed")
	}
	if CountProcesses(1) != 1 {
		t.Fatalf("CountProcesses=%d, want 1", CountProcesses(1))
	}
}
