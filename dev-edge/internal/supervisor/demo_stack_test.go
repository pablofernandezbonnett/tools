package supervisor

import "testing"

func TestDemoStackProcessesStartStopped(t *testing.T) {
	stack := NewDemoStack("./dev-edge.example.json", func(string, string) {})

	processes := stack.Processes()
	if len(processes) != 4 {
		t.Fatalf("len(processes) = %d, want 4", len(processes))
	}

	wantNames := []string{"demo-web", "demo-api", "demo-auth", "dev-edge"}
	for index, process := range processes {
		if process.Name != wantNames[index] {
			t.Fatalf("process[%d].Name = %q, want %q", index, process.Name, wantNames[index])
		}
		if process.State.Status != StatusStopped {
			t.Fatalf("process[%d].State.Status = %s, want %s", index, process.State.Status, StatusStopped)
		}
	}
}
