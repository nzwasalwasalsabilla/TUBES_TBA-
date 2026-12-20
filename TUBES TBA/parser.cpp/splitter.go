package main

import "unicode"

// isSymbol: karakter yang selalu menjadi lexeme sendiri
// (operator "=", "+", "-", "*", "/" dan delimiter "(", ")", ";").
func isSymbol(r rune) bool {
	switch r {
	case '=', '+', '-', '*', '/', '(', ')', ';':
		return true
	}
	return false
}

// Split memecah source code menjadi []string.
//   - spasi, tab, dan newline hanya menjadi pemisah (dibuang)
//   - simbol (= + - * / ( ) ;) menjadi string tersendiri
//   - karakter lain dikumpulkan apa adanya, sehingga "2total" atau "3.14"
//     tetap utuh dan nanti ditolak oleh semua DFA.
func Split(src string) []string {
	var result []string
	var cur []rune

	flush := func() {
		if len(cur) > 0 {
			result = append(result, string(cur))
			cur = cur[:0]
		}
	}

	for _, r := range src {
		switch {
		case unicode.IsSpace(r):
			flush()
		case isSymbol(r):
			flush()
			result = append(result, string(r))
		default:
			cur = append(cur, r)
		}
	}
	flush()
	return result
}
