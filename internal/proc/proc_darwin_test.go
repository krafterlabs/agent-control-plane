package proc

import (
	"errors"
	"testing"

	"acp/internal/constants"
)

func TestARecordForNoProcessIsGone(t *testing.T) {
	if _, err := record(1 << 30); !errors.Is(err, constants.ERR_PROC_GONE) {
		t.Fatalf("%v", err)
	}
}
