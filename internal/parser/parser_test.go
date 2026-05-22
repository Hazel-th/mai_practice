package parser

import (
	"strings"
	"testing"

	"mai_practice/internal/model"
)

func TestContinuation(t *testing.T) {
	s := `FROM alpine:3.19
RUN apk add --no-cache \
curl \
&& echo ok`
	p, err := Parse("", []byte(s))
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Instructions) != 2 {
		t.Fatalf("got %d instructions", len(p.Instructions))
	}
	if p.Instructions[1].Name != "RUN" || !strings.Contains(p.Instructions[1].Args, "apk add") {
		t.Fatalf("RUN merge: %+v", p.Instructions[1])
	}
}

func TestStripComment(t *testing.T) {
	s := `ENV FOO=bar #comment
`
	p := MustParse(s)
	if len(p.Instructions) != 1 || p.Instructions[0].Args != "FOO=bar" {
		t.Fatalf("%+v", p.Instructions)
	}
}

func TestStripCommentKeepsHashesInsideQuotes(t *testing.T) {
	s := "RUN echo '#keep' && echo \"also#keep\" #trim\n"
	p := MustParse(s)
	if len(p.Instructions) != 1 {
		t.Fatalf("got %d instructions", len(p.Instructions))
	}
	want := `echo '#keep' && echo "also#keep"`
	if p.Instructions[0].Args != want {
		t.Fatalf("got %q want %q", p.Instructions[0].Args, want)
	}
}

func TestInstructionUpper(t *testing.T) {
	raw := `from scratch
`
	var _ model.Instruction
	p := MustParse(raw)
	if len(p.Instructions) != 1 || p.Instructions[0].Name != "FROM" {
		t.Fatal(p.Instructions)
	}
}
