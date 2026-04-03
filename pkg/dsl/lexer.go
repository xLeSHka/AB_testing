//go:generate stringer -type=TokenType
package dsl

import (
	"strings"
	"unicode"
)

type TokenType int

const (
	EOF TokenType = iota
	ILLEGAL

	IDENT
	NUMBER
	STRING
	BOOLEAN

	AND
	OR
	NOT

	GT
	GTE
	LT
	LTE
	EQ
	NEQ

	IN
	NOT_IN

	LPAREN
	RPAREN
	LBRACKET
	RBRACKET
	COMMA
)

var tokenTypeStrings = []string{
	"EOF",
	"ILLEGAL",
	"IDENT",
	"NUMBER",
	"STRING",
	"BOOLEAN",
	"AND",
	"OR",
	"NOT",
	">",
	">=",
	"<",
	"<=",
	"=",
	"!=",
	"IN",
	"NOT IN",
	"(",
	")",
	"[",
	"]",
	",",
}

func (t TokenType) String() string {
	if int(t) < 0 || int(t) >= len(tokenTypeStrings) {
		return "UNKNOWN"
	}
	return tokenTypeStrings[t]
}

type Token struct {
	Type     TokenType
	Literal  string
	Position int
}

type Lexer struct {
	input string
	pos   int
}

func NewLexer(input string) *Lexer {
	return &Lexer{input: input}
}

func (l *Lexer) NextToken() Token {
	l.skipWhitespace()

	if l.pos >= len(l.input) {
		return Token{Type: EOF, Position: l.pos}
	}

	ch := l.input[l.pos]

	switch ch {
	case '(':
		l.pos++
		return Token{Type: LPAREN, Literal: "(", Position: l.pos - 1}
	case ')':
		l.pos++
		return Token{Type: RPAREN, Literal: ")", Position: l.pos - 1}
	case '[':
		l.pos++
		return Token{Type: LBRACKET, Literal: "[", Position: l.pos - 1}
	case ']':
		l.pos++
		return Token{Type: RBRACKET, Literal: "]", Position: l.pos - 1}
	case ',':
		l.pos++
		return Token{Type: COMMA, Literal: ",", Position: l.pos - 1}
	case '>':
		if l.peek() == '=' {
			l.pos += 2
			return Token{Type: GTE, Literal: ">=", Position: l.pos - 2}
		}
		l.pos++
		return Token{Type: GT, Literal: ">", Position: l.pos - 1}
	case '<':
		if l.peek() == '=' {
			l.pos += 2
			return Token{Type: LTE, Literal: "<=", Position: l.pos - 2}
		}
		l.pos++
		return Token{Type: LT, Literal: "<", Position: l.pos - 1}
	case '=':
		if l.peek() == '=' {
			l.pos += 2
			return Token{Type: EQ, Literal: "==", Position: l.pos - 2}
		}
	case '!':
		if l.peek() == '=' {
			l.pos += 2
			return Token{Type: NEQ, Literal: "!=", Position: l.pos - 2}
		}
	case '\'':
		return l.readString()
	}

	if isLetter(ch) {
		return l.readIdent()
	}

	if isDigit(ch) {
		return l.readNumber()
	}

	l.pos++
	return Token{Type: ILLEGAL, Literal: string(ch), Position: l.pos - 1}
}

func (l *Lexer) peek() byte {
	if l.pos+1 >= len(l.input) {
		return 0
	}
	return l.input[l.pos+1]
}

func (l *Lexer) skipWhitespace() {
	for l.pos < len(l.input) && unicode.IsSpace(rune(l.input[l.pos])) {
		l.pos++
	}
}

func (l *Lexer) readIdent() Token {
	start := l.pos
	for l.pos < len(l.input) && (isLetter(l.input[l.pos]) || isDigit(l.input[l.pos]) || l.input[l.pos] == '.') {
		l.pos++
	}
	lit := l.input[start:l.pos]
	upper := strings.ToUpper(lit)

	switch upper {
	case "AND":
		return Token{Type: AND, Literal: "AND", Position: start}
	case "OR":
		return Token{Type: OR, Literal: "OR", Position: start}
	case "NOT":
		currentPos := l.pos
		l.skipWhitespace()
		if l.pos+2 <= len(l.input) && strings.ToUpper(l.input[l.pos:l.pos+2]) == "IN" && (l.pos+2 >= len(l.input) || !isLetter(l.input[l.pos+2])) {
			l.pos += 2
			return Token{Type: NOT_IN, Literal: "NOT IN", Position: start}
		}
		l.pos = currentPos
		return Token{Type: NOT, Literal: "NOT", Position: start}
	case "IN":
		return Token{Type: IN, Literal: "IN", Position: start}
	case "TRUE":
		return Token{Type: BOOLEAN, Literal: "true", Position: start}
	case "FALSE":
		return Token{Type: BOOLEAN, Literal: "false", Position: start}
	}

	return Token{Type: IDENT, Literal: lit, Position: start}
}

func (l *Lexer) readNumber() Token {
	start := l.pos
	dotCount := 0
	for l.pos < len(l.input) && (isDigit(l.input[l.pos]) || l.input[l.pos] == '.') {
		if l.input[l.pos] == '.' {
			dotCount++
		}
		l.pos++
	}
	literal := l.input[start:l.pos]
	if dotCount > 1 {
		return Token{Type: ILLEGAL, Literal: literal, Position: start}
	}
	return Token{Type: NUMBER, Literal: l.input[start:l.pos], Position: start}
}

func (l *Lexer) readString() Token {
	start := l.pos
	l.pos++
	for l.pos < len(l.input) {
		if l.input[l.pos] == '\'' {
			literal := l.input[start+1 : l.pos]
			l.pos++
			return Token{
				Type:     STRING,
				Literal:  literal,
				Position: start,
			}
		}
		l.pos++
	}
	return Token{
		Type:     ILLEGAL,
		Literal:  l.input[start:l.pos],
		Position: start,
	}
}

func isLetter(ch byte) bool {
	return unicode.IsLetter(rune(ch)) || ch == '_'
}

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}
