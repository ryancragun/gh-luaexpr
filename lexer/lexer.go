package lexer

import (
	"fmt"
	"strings"
	"unicode"
)

// TokenType represents the type of token
type TokenType int

const (
	// Special tokens
	EOF TokenType = iota
	ILLEGAL

	// Keywords
	IF
	THEN
	ELSEIF
	ELSE
	END

	// Operators
	EQ     // ==
	NEQ    // != or ~=
	LT     // <
	GT     // >
	LTE    // <=
	GTE    // >=
	AND    // and
	OR     // or
	NOT    // not

	// Delimiters
	LPAREN // (
	RPAREN // )

	// Literals
	STRING     // "string" or 'string'
	IDENTIFIER // variable names, including dotted paths like needs.job.outputs.value
)

// Token represents a lexical token
type Token struct {
	Type     TokenType
	Literal  string
	Position int // Position in the input string
}

// Lexer tokenizes Lua expressions
type Lexer struct {
	input        string
	position     int  // current position in input (points to current char)
	readPosition int  // current reading position in input (after current char)
	ch           byte // current char under examination
}

// New creates a new Lexer
func New(input string) *Lexer {
	l := &Lexer{input: input}
	l.readChar()
	return l
}

// readChar reads the next character and advances position
func (l *Lexer) readChar() {
	if l.readPosition >= len(l.input) {
		l.ch = 0 // ASCII code for NUL, signifies EOF
	} else {
		l.ch = l.input[l.readPosition]
	}
	l.position = l.readPosition
	l.readPosition++
}

// peekChar looks at the next character without advancing
func (l *Lexer) peekChar() byte {
	if l.readPosition >= len(l.input) {
		return 0
	}
	return l.input[l.readPosition]
}

// NextToken returns the next token from the input
func (l *Lexer) NextToken() Token {
	var tok Token

	l.skipWhitespace()

	tok.Position = l.position

	switch l.ch {
	case '(':
		tok = Token{Type: LPAREN, Literal: "(", Position: l.position}
	case ')':
		tok = Token{Type: RPAREN, Literal: ")", Position: l.position}
	case '=':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = Token{Type: EQ, Literal: string(ch) + string(l.ch), Position: l.position - 1}
		} else {
			tok = Token{Type: ILLEGAL, Literal: string(l.ch), Position: l.position}
		}
	case '!':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = Token{Type: NEQ, Literal: string(ch) + string(l.ch), Position: l.position - 1}
		} else {
			tok = Token{Type: ILLEGAL, Literal: string(l.ch), Position: l.position}
		}
	case '~':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = Token{Type: NEQ, Literal: string(ch) + string(l.ch), Position: l.position - 1}
		} else {
			tok = Token{Type: ILLEGAL, Literal: string(l.ch), Position: l.position}
		}
	case '<':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = Token{Type: LTE, Literal: string(ch) + string(l.ch), Position: l.position - 1}
		} else {
			tok = Token{Type: LT, Literal: string(l.ch), Position: l.position}
		}
	case '>':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = Token{Type: GTE, Literal: string(ch) + string(l.ch), Position: l.position - 1}
		} else {
			tok = Token{Type: GT, Literal: string(l.ch), Position: l.position}
		}
	case '"':
		tok.Type = STRING
		tok.Literal = l.readString('"')
		tok.Position = l.position - len(tok.Literal)
		return tok
	case '\'':
		tok.Type = STRING
		tok.Literal = l.readString('\'')
		tok.Position = l.position - len(tok.Literal)
		return tok
	case ',':
		tok = Token{Type: IDENTIFIER, Literal: ",", Position: l.position}
	case '.':
		tok = Token{Type: IDENTIFIER, Literal: ".", Position: l.position}
	case 0:
		tok.Literal = ""
		tok.Type = EOF
	default:
		if isLetter(l.ch) {
			tok.Position = l.position
			tok.Literal = l.readIdentifier()
			tok.Type = lookupIdent(tok.Literal)
			return tok
		} else if isDigit(l.ch) {
			tok.Position = l.position
			tok.Literal = l.readNumber()
			tok.Type = IDENTIFIER // Numbers are treated as identifiers
			return tok
		} else {
			tok = Token{Type: ILLEGAL, Literal: string(l.ch), Position: l.position}
		}
	}

	l.readChar()
	return tok
}

// readString reads a string literal enclosed in quotes
func (l *Lexer) readString(quote byte) string {
	var result strings.Builder
	result.WriteByte(quote) // Include opening quote

	l.readChar() // Skip opening quote

	for l.ch != quote && l.ch != 0 {
		if l.ch == '\\' && l.peekChar() == quote {
			// Handle escaped quotes
			result.WriteByte(l.ch)
			l.readChar()
			result.WriteByte(l.ch)
			l.readChar()
		} else {
			result.WriteByte(l.ch)
			l.readChar()
		}
	}

	if l.ch == 0 {
		// Unclosed string
		return result.String() // Return what we have, parser will handle error
	}

	result.WriteByte(quote) // Include closing quote
	l.readChar()            // Skip closing quote

	return result.String()
}

// readIdentifier reads an identifier (including dotted paths, hyphens, and function calls)
func (l *Lexer) readIdentifier() string {
	position := l.position
	for isLetter(l.ch) || isDigit(l.ch) || l.ch == '.' || l.ch == '_' || l.ch == '-' || l.ch == '[' || l.ch == ']' {
		l.readChar()
	}
	
	// Check if this is a function call (identifier followed by '(')
	if l.ch == '(' {
		// Read the entire function call including nested parentheses
		parenDepth := 1
		l.readChar() // consume '('
		
		for parenDepth > 0 && l.ch != 0 {
			if l.ch == '(' {
				parenDepth++
			} else if l.ch == ')' {
				parenDepth--
			}
			l.readChar()
		}
	}
	
	return l.input[position:l.position]
}

// readNumber reads a number
func (l *Lexer) readNumber() string {
	position := l.position
	for isDigit(l.ch) {
		l.readChar()
	}
	return l.input[position:l.position]
}

// skipWhitespace skips whitespace characters
func (l *Lexer) skipWhitespace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\n' || l.ch == '\r' {
		l.readChar()
	}
}

// isLetter checks if a character is a letter
func isLetter(ch byte) bool {
	return unicode.IsLetter(rune(ch)) || ch == '_'
}

// isDigit checks if a character is a digit
func isDigit(ch byte) bool {
	return '0' <= ch && ch <= '9'
}

// lookupIdent checks if an identifier is a keyword
func lookupIdent(ident string) TokenType {
	keywords := map[string]TokenType{
		"if":     IF,
		"then":   THEN,
		"elseif": ELSEIF,
		"else":   ELSE,
		"end":    END,
		"and":    AND,
		"or":     OR,
		"not":    NOT,
	}

	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENTIFIER
}

// TokenTypeString returns a string representation of a token type
func TokenTypeString(t TokenType) string {
	switch t {
	case EOF:
		return "EOF"
	case ILLEGAL:
		return "ILLEGAL"
	case IF:
		return "IF"
	case THEN:
		return "THEN"
	case ELSEIF:
		return "ELSEIF"
	case ELSE:
		return "ELSE"
	case END:
		return "END"
	case EQ:
		return "EQ"
	case NEQ:
		return "NEQ"
	case LT:
		return "LT"
	case GT:
		return "GT"
	case LTE:
		return "LTE"
	case GTE:
		return "GTE"
	case AND:
		return "AND"
	case OR:
		return "OR"
	case NOT:
		return "NOT"
	case LPAREN:
		return "LPAREN"
	case RPAREN:
		return "RPAREN"
	case STRING:
		return "STRING"
	case IDENTIFIER:
		return "IDENTIFIER"
	default:
		return "UNKNOWN"
	}
}

// String returns a string representation of a token
func (t Token) String() string {
	return fmt.Sprintf("{Type: %s, Literal: %q, Position: %d}", TokenTypeString(t.Type), t.Literal, t.Position)
}
