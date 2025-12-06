package newexprdemo

import (
	"testing"
	"time"
)

func TestPersonJSONVariants(t *testing.T) {
	name := "alice"
	born := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

	got1, err1 := personJSONWithAmp(name, born)
	got2, err2 := personJSONWithPtr(name, born)
	got3, err3 := personJSONWithNewExpr(name, born)

	if err1 != nil {
		t.Fatalf("personJSONWithAmp failed: %v", err1)
	}
	if err2 != nil {
		t.Fatalf("personJSONWithPtr failed: %v", err2)
	}
	if err3 != nil {
		t.Fatalf("personJSONWithNewExpr failed: %v", err3)
	}

	want := string(got1)

	// All three variants should produce identical JSON output
	if string(got2) != want {
		t.Fatalf("personJSONWithAmp and personJSONWithPtr differ:\ngot1: %s\ngot2: %s", want, string(got2))
	}
	if string(got3) != want {
		t.Fatalf("personJSONWithAmp and personJSONWithNewExpr differ:\ngot1: %s\ngot3: %s", want, string(got3))
	}
}
