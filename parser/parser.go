package parser

import (
	"fmt"
	"strings"

	"github.com/ryancragun/gh-luaexpr/lexer"
)

// Parser parses tokens into an AST
type Parser struct {
	l         *lexer.Lexer
	curToken  lexer.Token
	peekToken lexer.Token
	errors    []string
}

// New creates a new Parser
func New(l *lexer.Lexer) *Parser {
	p := &Parser{
		l:      l,
		errors: []string{},
	}

	// Read two tokens to initialize curToken and peekToken
	p.nextToken()
	p.nextToken()

	return p
}

// Errors returns the parser errors
func (p *Parser) Errors() []string {
	return p.errors
}

// nextToken advances to the next token
func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken()
}

// curTokenIs checks if current token is of given type
func (p *Parser) curTokenIs(t lexer.TokenType) bool {
	return p.curToken.Type == t
}

// peekTokenIs checks if peek token is of given type
func (p *Parser) peekTokenIs(t lexer.TokenType) bool {
	return p.peekToken.Type == t
}

// expectPeek checks peek token and advances if it matches
func (p *Parser) expectPeek(t lexer.TokenType) bool {
	if p.peekTokenIs(t) {
		p.nextToken()
		return true
	}
	p.peekError(t)
	return false
}

// peekError adds an error for unexpected peek token
func (p *Parser) peekError(t lexer.TokenType) {
	msg := fmt.Sprintf("Error: Expected '%s' but got '%s' at position %d",
		lexer.TokenTypeString(t),
		lexer.TokenTypeString(p.peekToken.Type),
		p.peekToken.Position)
	p.errors = append(p.errors, msg)
}

// addError adds a custom error message
func (p *Parser) addError(msg string) {
	p.errors = append(p.errors, msg)
}

// Parse parses the input and returns the root AST node
func (p *Parser) Parse() (Node, error) {
	// Skip optional leading 'if' keyword
	if p.curTokenIs(lexer.IF) {
		p.nextToken()
	}

	expr := p.parseIfExpression()

	if len(p.errors) > 0 {
		return nil, fmt.Errorf("%s", p.errors[0])
	}

	return expr, nil
}

// parseIfExpression parses an if/then/elseif/else/end expression
func (p *Parser) parseIfExpression() *IfExpression {
	expr := &IfExpression{}

	// Parse condition
	expr.Condition = p.parseOrExpression()
	if expr.Condition == nil {
		p.addError(fmt.Sprintf("Error: Expected condition after 'if' keyword at position %d", p.curToken.Position))
		return nil
	}

	// Expect 'then'
	if !p.expectPeek(lexer.THEN) {
		return nil
	}
	p.nextToken()

	// Parse then value
	expr.ThenValue = p.parseValue()
	if expr.ThenValue == nil {
		p.addError(fmt.Sprintf("Error: Expected value after 'then' keyword at position %d", p.curToken.Position))
		return nil
	}

	// Parse elseif branches
	for p.peekTokenIs(lexer.ELSEIF) {
		p.nextToken() // consume elseif
		p.nextToken() // move to condition

		branch := ElseIfBranch{}
		branch.Condition = p.parseOrExpression()
		if branch.Condition == nil {
			p.addError(fmt.Sprintf("Error: Expected condition after 'elseif' keyword at position %d", p.curToken.Position))
			return nil
		}

		if !p.expectPeek(lexer.THEN) {
			return nil
		}
		p.nextToken()

		branch.ThenValue = p.parseValue()
		if branch.ThenValue == nil {
			p.addError(fmt.Sprintf("Error: Expected value after 'then' keyword at position %d", p.curToken.Position))
			return nil
		}

		expr.ElseIfBranches = append(expr.ElseIfBranches, branch)
	}

	// Parse else clause
	if p.peekTokenIs(lexer.ELSE) {
		p.nextToken() // consume else
		p.nextToken() // move to value

		expr.ElseValue = p.parseValue()
		if expr.ElseValue == nil {
			p.addError(fmt.Sprintf("Error: Expected value after 'else' keyword at position %d", p.curToken.Position))
			return nil
		}
	}

	// Expect 'end' (optional - may not be present)
	if p.peekTokenIs(lexer.END) {
		p.nextToken() // consume 'end'
	}

	return expr
}

// parseValue parses a value (which could be a nested if expression, string, or identifier)
func (p *Parser) parseValue() Node {
	// Check for nested if expression
	if p.curTokenIs(lexer.IF) {
		p.nextToken()
		return p.parseIfExpression()
	}

	// Check for string literal
	if p.curTokenIs(lexer.STRING) {
		return &Literal{Value: p.curToken.Literal, IsString: true}
	}

	// Check for identifier (including numbers, booleans, etc.)
	if p.curTokenIs(lexer.IDENTIFIER) {
		return &Identifier{Name: p.curToken.Literal}
	}

	// Check for parenthesized expression
	if p.curTokenIs(lexer.LPAREN) {
		return p.parseParenExpression()
	}

	return nil
}

// parseOrExpression parses an 'or' expression (lowest precedence)
func (p *Parser) parseOrExpression() Node {
	left := p.parseAndExpression()

	for p.peekTokenIs(lexer.OR) {
		p.nextToken() // consume 'or'
		op := p.curToken.Literal
		p.nextToken() // move to right operand

		right := p.parseAndExpression()
		left = &BinaryOp{
			Left:     left,
			Operator: op,
			Right:    right,
		}
	}

	return left
}

// parseAndExpression parses an 'and' expression
func (p *Parser) parseAndExpression() Node {
	left := p.parseComparisonExpression()

	for p.peekTokenIs(lexer.AND) {
		p.nextToken() // consume 'and'
		op := p.curToken.Literal
		p.nextToken() // move to right operand

		right := p.parseComparisonExpression()
		left = &BinaryOp{
			Left:     left,
			Operator: op,
			Right:    right,
		}
	}

	return left
}

// parseComparisonExpression parses comparison expressions (==, !=, <, >, <=, >=)
func (p *Parser) parseComparisonExpression() Node {
	left := p.parseUnaryExpression()

	if p.peekTokenIs(lexer.EQ) || p.peekTokenIs(lexer.NEQ) ||
		p.peekTokenIs(lexer.LT) || p.peekTokenIs(lexer.GT) ||
		p.peekTokenIs(lexer.LTE) || p.peekTokenIs(lexer.GTE) {
		p.nextToken() // consume operator
		op := p.curToken.Literal
		p.nextToken() // move to right operand

		right := p.parseUnaryExpression()
		return &BinaryOp{
			Left:     left,
			Operator: op,
			Right:    right,
		}
	}

	return left
}

// parseUnaryExpression parses unary expressions (not)
func (p *Parser) parseUnaryExpression() Node {
	if p.curTokenIs(lexer.NOT) {
		op := p.curToken.Literal
		p.nextToken() // move to operand

		operand := p.parseUnaryExpression()
		return &UnaryOp{
			Operator: op,
			Operand:  operand,
		}
	}

	return p.parsePrimaryExpression()
}

// parsePrimaryExpression parses primary expressions (literals, identifiers, parenthesized expressions, function calls)
func (p *Parser) parsePrimaryExpression() Node {
	switch p.curToken.Type {
	case lexer.STRING:
		return &Literal{Value: p.curToken.Literal, IsString: true}
	case lexer.IDENTIFIER:
		ident := p.curToken.Literal
		// Check if this is a function call (identifier followed by '(')
		if p.peekTokenIs(lexer.LPAREN) {
			return p.parseFunctionCall(ident)
		}
		return &Identifier{Name: ident}
	case lexer.LPAREN:
		return p.parseParenExpression()
	default:
		p.addError(fmt.Sprintf("Error: Unexpected token '%s' at position %d",
			lexer.TokenTypeString(p.curToken.Type), p.curToken.Position))
		return nil
	}
}

// parseParenExpression parses a parenthesized expression
func (p *Parser) parseParenExpression() Node {
	p.nextToken() // skip '('

	expr := p.parseOrExpression()

	if !p.expectPeek(lexer.RPAREN) {
		p.addError(fmt.Sprintf("Error: Unmatched opening parenthesis at position %d", p.curToken.Position))
		return nil
	}

	return &ParenExpr{Expression: expr}
}

// parseFunctionCall parses a function call (identifier followed by parentheses with arguments)
func (p *Parser) parseFunctionCall(funcName string) Node {
	p.nextToken() // consume '('
	
	// Build the function call by capturing all tokens until matching ')'
	var result strings.Builder
	result.WriteString(funcName)
	result.WriteString("(")
	
	parenDepth := 1
	lastWasComma := false
	
	for parenDepth > 0 && !p.curTokenIs(lexer.EOF) {
		if p.curTokenIs(lexer.LPAREN) {
			parenDepth++
			result.WriteString("(")
			lastWasComma = false
		} else if p.curTokenIs(lexer.RPAREN) {
			parenDepth--
			if parenDepth > 0 {
				result.WriteString(")")
			}
			lastWasComma = false
		} else {
			// Add space after comma
			if lastWasComma {
				result.WriteString(" ")
			}
			
			literal := p.curToken.Literal
			result.WriteString(literal)
			
			// Check if this token ends with a comma (for function arguments)
			lastWasComma = strings.HasSuffix(literal, ",")
		}
		
		if parenDepth > 0 {
			p.nextToken()
		}
	}
	
	result.WriteString(")")
	
	return &Identifier{Name: result.String()}
}
