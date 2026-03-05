package parser

import "fmt"

// Node is the interface that all AST nodes implement
type Node interface {
	Type() string
	String() string
}

// IfExpression represents an if/then/elseif/else/end expression
type IfExpression struct {
	Condition      Node
	ThenValue      Node
	ElseIfBranches []ElseIfBranch
	ElseValue      Node
}

func (ie *IfExpression) Type() string { return "IfExpression" }
func (ie *IfExpression) String() string {
	result := fmt.Sprintf("if (%s) then %s", ie.Condition.String(), ie.ThenValue.String())
	for _, branch := range ie.ElseIfBranches {
		result += fmt.Sprintf(" elseif (%s) then %s", branch.Condition.String(), branch.ThenValue.String())
	}
	if ie.ElseValue != nil {
		result += fmt.Sprintf(" else %s", ie.ElseValue.String())
	}
	result += " end"
	return result
}

// ElseIfBranch represents an elseif branch
type ElseIfBranch struct {
	Condition Node
	ThenValue Node
}

// BinaryOp represents a binary operation (e.g., a == b, a and b)
type BinaryOp struct {
	Left     Node
	Operator string
	Right    Node
}

func (bo *BinaryOp) Type() string { return "BinaryOp" }
func (bo *BinaryOp) String() string {
	return fmt.Sprintf("(%s %s %s)", bo.Left.String(), bo.Operator, bo.Right.String())
}

// UnaryOp represents a unary operation (e.g., not a)
type UnaryOp struct {
	Operator string
	Operand  Node
}

func (uo *UnaryOp) Type() string { return "UnaryOp" }
func (uo *UnaryOp) String() string {
	return fmt.Sprintf("(%s %s)", uo.Operator, uo.Operand.String())
}

// Literal represents a literal value (string, number, boolean)
type Literal struct {
	Value    string
	IsString bool
}

func (l *Literal) Type() string { return "Literal" }
func (l *Literal) String() string {
	return l.Value
}

// Identifier represents an identifier (variable name, including dotted paths)
type Identifier struct {
	Name string
}

func (i *Identifier) Type() string { return "Identifier" }
func (i *Identifier) String() string {
	return i.Name
}

// ParenExpr represents an expression wrapped in parentheses
type ParenExpr struct {
	Expression Node
}

func (pe *ParenExpr) Type() string { return "ParenExpr" }
func (pe *ParenExpr) String() string {
	return fmt.Sprintf("(%s)", pe.Expression.String())
}
