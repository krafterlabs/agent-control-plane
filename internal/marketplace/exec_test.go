package marketplace

import (
	"context"
	"testing"
)

func TestRunReportsTheExitCodeAndOutput(t *testing.T) {
	code, out, _, err := run(context.Background(), []string{"sh", "-c", "echo hi; exit 3"})
	if err != nil || code != 3 || out != "hi\n" {
		t.Fatalf("code=%d out=%q err=%v", code, out, err)
	}
	if _, _, _, err := run(context.Background(), []string{"acp-no-such-program"}); err == nil {
		t.Fatal("a missing program was not reported")
	}
}
