package features

import "testing"

func TestParseReadsFlags(t *testing.T) {
	set, err := Parse([]byte(`{"spotlight": true, "updates": false}`))
	if err != nil {
		t.Fatal(err)
	}
	if !set.Enabled("spotlight") || set.Enabled("updates") {
		t.Fatalf("set = %v", set)
	}
}

func TestUnknownFlagsAreOff(t *testing.T) {
	set, _ := Parse([]byte(`{"spotlight": true}`))

	if set.Enabled("typo") {
		t.Fatal("an unknown flag must not enable anything")
	}
}

func TestParseRejectsInvalidJSONAndNonBooleans(t *testing.T) {
	for _, in := range []string{`{`, `{"spotlight": "yes"}`, `[]`} {
		if _, err := Parse([]byte(in)); err == nil {
			t.Errorf("Parse(%s) error = nil", in)
		}
	}
}

func TestNilSetIsSafe(t *testing.T) {
	var set Set
	if set.Enabled("anything") {
		t.Fatal("zero value must report everything off")
	}
}

func TestDefaultIsTheEmbeddedFile(t *testing.T) {
	set := Default()

	if !set.Enabled("spotlight") {
		t.Fatalf("Default() = %v, want the flags from features.json", set)
	}
}
