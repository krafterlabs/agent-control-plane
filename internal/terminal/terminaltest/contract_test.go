package terminaltest

import (
	"testing"

	"acp/internal/terminal/fake"
)

func TestFakeHostMeetsTheContract(t *testing.T) {
	Contract(t, fake.New(), []string{"cat"})
}
