package main

type Token string

const (
	VAR      Token = "VAR"
	INT_LIT  Token = "INT_LIT"
	ASSIGN   Token = "ASSIGN"
	ARITH_OP Token = "ARITH_OP"
	LPAREN   Token = "LPAREN"
	RPAREN   Token = "RPAREN"
	SEMI     Token = "SEMI"

	Rejected Token = "rejected"
)
