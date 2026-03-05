package translator

import (
	"fmt"
	"strings"

	"github.com/ryancragun/gh-luaexpr/parser"
)

// Translate converts an AST node to GitHub Actions expression syntax
func Translate(node parser.Node) (string, error) {
	if node == nil {
		return "", fmt.Errorf("cannot translate nil node")
	}

	result := translateNode(node)
	return result, nil
}

// translateNode recursively translates AST nodes
func translateNode(node parser.Node) string {
	switch n := node.(type) {
	case *parser.IfExpression:
		return translateIfExpression(n)
	case *parser.BinaryOp:
		return translateBinaryOp(n)
	case *parser.UnaryOp:
		return translateUnaryOp(n)
	case *parser.Literal:
		return translateLiteral(n)
	case *parser.Identifier:
		return translateIdentifier(n)
	case *parser.ParenExpr:
		return translateParenExpr(n)
	default:
		return ""
	}
}

// translateIfExpression translates an if expression to GitHub Actions syntax
// Format: (condition) && thenValue || (condition2) && thenValue2 || ... || elseValue
func translateIfExpression(node *parser.IfExpression) string {
	// Check if this is a simple boolean conversion pattern: condition then 'true' else 'false'
	// In this case, we can just return the condition itself
	if isBooleanConversion(node) {
		return translateNode(node.Condition)
	}

	var parts []string

	// Main if branch: (condition) && thenValue
	condition := translateNode(node.Condition)
	thenValue := translateNode(node.ThenValue)

	// Wrap nested if expressions in parentheses
	if _, ok := node.ThenValue.(*parser.IfExpression); ok {
		thenValue = "(" + thenValue + ")"
	}

	// CRITICAL: Always wrap condition in parentheses
	parts = append(parts, fmt.Sprintf("(%s) && %s", condition, thenValue))

	// ElseIf branches: (condition) && thenValue
	for _, branch := range node.ElseIfBranches {
		condition := translateNode(branch.Condition)
		thenValue := translateNode(branch.ThenValue)

		// Wrap nested if expressions in parentheses
		if _, ok := branch.ThenValue.(*parser.IfExpression); ok {
			thenValue = "(" + thenValue + ")"
		}

		// CRITICAL: Always wrap condition in parentheses
		parts = append(parts, fmt.Sprintf("(%s) && %s", condition, thenValue))
	}

	// Else clause (no condition, just the value)
	if node.ElseValue != nil {
		elseValue := translateNode(node.ElseValue)

		// Wrap nested if expressions in parentheses
		if _, ok := node.ElseValue.(*parser.IfExpression); ok {
			elseValue = "(" + elseValue + ")"
		}

		parts = append(parts, elseValue)
	}

	// Join all parts with ||
	return strings.Join(parts, " || ")
}

// isBooleanConversion checks if an if expression is a simple boolean conversion
// Pattern: condition then 'true' else 'false' (or "true"/"false")
func isBooleanConversion(node *parser.IfExpression) bool {
	// Must have no elseif branches
	if len(node.ElseIfBranches) > 0 {
		return false
	}

	// Must have an else clause
	if node.ElseValue == nil {
		return false
	}

	// Check if then value is 'true' or "true"
	thenLit, thenOk := node.ThenValue.(*parser.Literal)
	if !thenOk || !thenLit.IsString {
		return false
	}
	if thenLit.Value != "'true'" && thenLit.Value != "\"true\"" {
		return false
	}

	// Check if else value is 'false' or "false"
	elseLit, elseOk := node.ElseValue.(*parser.Literal)
	if !elseOk || !elseLit.IsString {
		return false
	}
	if elseLit.Value != "'false'" && elseLit.Value != "\"false\"" {
		return false
	}

	return true
}

// translateBinaryOp translates a binary operation
func translateBinaryOp(node *parser.BinaryOp) string {
	left := translateNode(node.Left)
	right := translateNode(node.Right)
	op := translateOperator(node.Operator)

	// Add parentheses around 'and' expressions when they're part of an 'or' expression
	// to ensure proper precedence: (a && b) || c
	if node.Operator == "or" {
		// Check if left side is an 'and' operation
		if leftBinOp, ok := node.Left.(*parser.BinaryOp); ok && leftBinOp.Operator == "and" {
			left = "(" + left + ")"
		}
		// Check if right side is an 'and' operation
		if rightBinOp, ok := node.Right.(*parser.BinaryOp); ok && rightBinOp.Operator == "and" {
			right = "(" + right + ")"
		}
	}

	return fmt.Sprintf("%s %s %s", left, op, right)
}

// translateUnaryOp translates a unary operation
func translateUnaryOp(node *parser.UnaryOp) string {
	operand := translateNode(node.Operand)
	op := translateOperator(node.Operator)

	// If operand is complex (binary op), it might need parentheses
	// but since we're in a condition that will be wrapped, we can keep it simple
	return fmt.Sprintf("%s%s", op, operand)
}

// translateLiteral translates a literal value
func translateLiteral(node *parser.Literal) string {
	// Convert nil to null if needed
	if node.Value == "nil" {
		return "null"
	}
	return node.Value
}

// translateIdentifier translates an identifier
func translateIdentifier(node *parser.Identifier) string {
	return node.Name
}

// translateParenExpr translates a parenthesized expression
func translateParenExpr(node *parser.ParenExpr) string {
	return "(" + translateNode(node.Expression) + ")"
}

// translateOperator translates Lua operators to GitHub Actions operators
func translateOperator(op string) string {
	switch op {
	case "and":
		return "&&"
	case "or":
		return "||"
	case "not":
		return "!"
	case "~=":
		return "!="
	default:
		return op // ==, !=, <, >, <=, >= remain the same
	}
}
