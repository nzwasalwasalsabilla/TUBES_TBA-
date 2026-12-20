package main

// Setiap DFA ditulis mengikuti gambar rancangan (STD):
// state diberi nama q0, q1, ... dan state jebakan (trap) ada di akhir.

func isLetter(r rune) bool { return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') }
func isDigit(r rune) bool  { return r >= '0' && r <= '9' }

// ---------- 1. dfaVariable ----------
// q0 --[A-Za-z_]--> q1 ; q1 --[A-Za-z0-9_]--> q1 ; selain itu --> q2 (trap)
// Accepting: q1

func dfaVariable(s string) Token {
	const (
		q0 = iota
		q1
		q2 // trap
	)
	state := q0
	for _, r := range s {
		switch state {
		case q0:
			if isLetter(r) || r == '_' {
				state = q1
			} else {
				state = q2
			}
		case q1:
			if isLetter(r) || isDigit(r) || r == '_' {
				state = q1
			} else {
				state = q2
			}
		case q2:
			state = q2
		}
	}
	if state == q1 {
		return VAR
	}
	return Rejected
}

// ---------- 2. dfaInteger ----------
// q0 --[0-9]--> q1 ; q1 --[0-9]--> q1 ; selain itu --> q2 (trap)
// Accepting: q1

func dfaInteger(s string) Token {
	const (
		q0 = iota
		q1
		q2 // trap
	)
	state := q0
	for _, r := range s {
		switch state {
		case q0:
			if isDigit(r) {
				state = q1
			} else {
				state = q2
			}
		case q1:
			if isDigit(r) {
				state = q1
			} else {
				state = q2
			}
		case q2:
			state = q2
		}
	}
	if state == q1 {
		return INT_LIT
	}
	return Rejected
}

// ---------- 3. dfaAssignOp ----------
// q0 --"="--> q1 ; selain itu --> q2 (trap) ; q1 --apa pun--> q2
// Accepting: q1

func dfaAssignOp(s string) Token {
	const (
		q0 = iota
		q1
		q2 // trap
	)
	state := q0
	for _, r := range s {
		switch state {
		case q0:
			if r == '=' {
				state = q1
			} else {
				state = q2
			}
		case q1:
			state = q2
		case q2:
			state = q2
		}
	}
	if state == q1 {
		return ASSIGN
	}
	return Rejected
}

// ---------- 4. dfaArithOp ----------
// q0 --{+,-,*,/}--> q1 ; selain itu --> q2 (trap) ; q1 --apa pun--> q2
// Accepting: q1

func dfaArithOp(s string) Token {
	const (
		q0 = iota
		q1
		q2 // trap
	)
	state := q0
	for _, r := range s {
		switch state {
		case q0:
			if r == '+' || r == '-' || r == '*' || r == '/' {
				state = q1
			} else {
				state = q2
			}
		case q1:
			state = q2
		case q2:
			state = q2
		}
	}
	if state == q1 {
		return ARITH_OP
	}
	return Rejected
}

// ---------- 5. dfaDelimiter ----------
// q0 --"("--> q1 (LPAREN)
// q0 --")"--> q2 (RPAREN)
// q0 --";"--> q3 (SEMI)
// selain itu --> q4 (trap) ; q1/q2/q3 --apa pun--> q4
// Accepting: q1, q2, q3

func dfaDelimiter(s string) Token {
	const (
		q0 = iota
		q1 // LPAREN
		q2 // RPAREN
		q3 // SEMI
		q4 // trap
	)
	state := q0
	for _, r := range s {
		switch state {
		case q0:
			switch r {
			case '(':
				state = q1
			case ')':
				state = q2
			case ';':
				state = q3
			default:
				state = q4
			}
		case q1, q2, q3:
			state = q4
		case q4:
			state = q4
		}
	}
	switch state {
	case q1:
		return LPAREN
	case q2:
		return RPAREN
	case q3:
		return SEMI
	}
	return Rejected
}

// ---------- Multi-DFA ----------

type dfaFunc func(string) Token

var dfaList = []dfaFunc{
	dfaVariable,  // prioritas 1
	dfaInteger,   // prioritas 2
	dfaAssignOp,  // prioritas 3
	dfaArithOp,   // prioritas 4
	dfaDelimiter, // prioritas 5
}

// Classify mengecek satu string ke semua DFA secara berurutan.
// Mengembalikan token DFA pertama yang menerima, atau (Rejected, false).
func Classify(s string) (Token, bool) {
	for _, dfa := range dfaList {
		if tok := dfa(s); tok != Rejected {
			return tok, true
		}
	}
	return Rejected, false
}

// MultiDFA mengklasifikasikan seluruh []string menjadi []Token.
// Jika ada satu string yang ditolak semua DFA, berhenti dan ok=false
// (artinya "Syntax Error"); rejected berisi string penyebabnya.
func MultiDFA(parts []string) (tokens []Token, rejected string, ok bool) {
	for _, p := range parts {
		tok, accepted := Classify(p)
		if !accepted {
			return nil, p, false
		}
		tokens = append(tokens, tok)
	}
	return tokens, "", true
}
