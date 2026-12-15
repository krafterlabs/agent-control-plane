package task

import "testing"

func TestParsePriorityTable(t *testing.T) {
	cases := []struct {
		in      string
		want    Priority
		wantErr bool
	}{
		{"low", PriorityLow, false}, {"HIGH", PriorityHigh, false}, {"", PriorityNormal, false},
		{"normal", PriorityNormal, false}, {"urgent", 0, true},
	}
	for _, c := range cases {
		got, err := ParsePriority(c.in)
		if (err != nil) != c.wantErr || (!c.wantErr && got != c.want) {
			t.Errorf("%q: %v %v", c.in, got, err)
		}
	}
}

func TestScoresTotalAndBriefFile(t *testing.T) {
	if got := (Scores{Scope: 1, Uncertainty: 2, Impact: 3, Coordination: 2}).Total(); got != 8 {
		t.Fatal(got)
	}
	if BriefFile("/d", "T1") != "/d/T1.md" {
		t.Fatal(BriefFile("/d", "T1"))
	}
}

func TestStateAndDispositionPredicates(t *testing.T) {
	for _, s := range []State{Closed, Failed, Dropped} {
		if !s.Terminal() {
			t.Errorf("%s should be terminal", s)
		}
	}
	if Running.Terminal() {
		t.Error("running is not terminal")
	}
	for _, d := range []Disposition{Accepted, FailedD, DroppedD} {
		if !d.Valid() {
			t.Errorf("%v should be valid", d)
		}
	}
	if Disposition("bogus").Valid() {
		t.Error("unknown disposition is valid")
	}
}
