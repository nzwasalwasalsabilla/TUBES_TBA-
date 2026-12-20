package main

import (
	"reflect"
	"testing"
)

func TestDFAIndividual(t *testing.T) {
	cases := []struct {
		name string
		fn   dfaFunc
		in   string
		want Token
	}{
		{"var huruf", dfaVariable, "total", VAR},
		{"var underscore", dfaVariable, "_a1", VAR},
		{"var diawali digit", dfaVariable, "2total", Rejected},
		{"var kosong", dfaVariable, "", Rejected},
		{"var simbol", dfaVariable, "a-b", Rejected},
		{"int", dfaInteger, "500", INT_LIT},
		{"int ada huruf", dfaInteger, "5a", Rejected},
		{"int desimal", dfaInteger, "3.14", Rejected},
		{"assign", dfaAssignOp, "=", ASSIGN},
		{"assign ganda", dfaAssignOp, "==", Rejected},
		{"arith +", dfaArithOp, "+", ARITH_OP},
		{"arith /", dfaArithOp, "/", ARITH_OP},
		{"arith ganda", dfaArithOp, "++", Rejected},
		{"lparen", dfaDelimiter, "(", LPAREN},
		{"rparen", dfaDelimiter, ")", RPAREN},
		{"semi", dfaDelimiter, ";", SEMI},
		{"delim ganda", dfaDelimiter, "()", Rejected},
		{"delim lain", dfaDelimiter, "{", Rejected},
	}
	for _, c := range cases {
		if got := c.fn(c.in); got != c.want {
			t.Errorf("%s: %q -> %v, want %v", c.name, c.in, got, c.want)
		}
	}
}

func TestSplit(t *testing.T) {
	got := Split("total = (harga + 500) * jumlah;")
	want := []string{"total", "=", "(", "harga", "+", "500", ")", "*", "jumlah", ";"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestMultiDFA(t *testing.T) {
	toks, _, ok := MultiDFA(Split("total = ( ( harga + 500 ) * jumlah ) ;"))
	want := []Token{VAR, ASSIGN, LPAREN, LPAREN, VAR, ARITH_OP, INT_LIT, RPAREN, ARITH_OP, VAR, RPAREN, SEMI}
	if !ok || !reflect.DeepEqual(toks, want) {
		t.Errorf("got %v ok=%v", toks, ok)
	}
	if _, bad, ok := MultiDFA(Split("2total = 10 + 3.14;")); ok || bad != "2total" {
		t.Errorf("harus Syntax Error di 2total, got ok=%v bad=%q", ok, bad)
	}
}
