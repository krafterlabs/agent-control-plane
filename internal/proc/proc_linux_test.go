package proc

import (
	"os"
	"testing"
)

func TestPidsIncludesThisProcess(t *testing.T) {
	pids, err := Pids()
	if err != nil {
		t.Skipf("process table unavailable: %v", err)
	}
	for _, p := range pids {
		if p == os.Getpid() {
			return
		}
	}
	t.Fatalf("own pid %d missing from %d pids", os.Getpid(), len(pids))
}
