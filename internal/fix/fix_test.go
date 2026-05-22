package fix

import (
	"testing"

	"mai_practice/internal/model"
)

func TestApplyMaintainer(t *testing.T) {
	raw := []byte("MAINTAINER bob@corp\n")
	findings := []model.Finding{{
		RuleID:      "META-001",
		Line:        1,
		AutoFixable: true,
		FixHint:     `LABEL maintainer="bob@corp"`,
	}}
	got, err := Apply(raw, findings)
	if err != nil {
		t.Fatal(err)
	}
	want := []byte(`LABEL maintainer="bob@corp"` + "\n")
	if string(got) != string(want) {
		t.Fatalf("got %q want %q", got, want)
	}
}
