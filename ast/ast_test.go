package ast

import (
	"testing"

	"github.com/alex-njaiya/interpreter_in_go/token"
)


func TestString(t *testing.T) {
	program := &Program{
		Statements: []Statement{
			&LetStatement{
				Token: token.Token{Type: token.LET, Literal: "let"},
				Name: &Identifier{
					Token: token.Token{Type: token.IDENT, Literal: "var"},
					Value: "var",
				},
				Value: &Identifier{
					Token: token.Token{Type: token.IDENT, Literal: "anothervar"},
					Value: "anotherVar",
				},
			},
		},
	}

	if program.String() != "let var = anotherVar;" {
		t.Errorf("program.String() wring. got=%q", program.String())
	}
}