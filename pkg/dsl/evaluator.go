package dsl

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Expr struct {
	Token Token
	LHS   *Expr
	RHS   *Expr
	List  []*Expr
}

func (e *Expr) Precedence() int {
	switch e.Token.Type {
	case AND:
		return 2
	case NOT:
		return 3
	case OR:
		return 1
	default:
		return 0
	}
}

func (e *Expr) Position() int {
	return e.Token.Position
}

//nolint:cyclop
func (e *Expr) Eval(ctx *UserContext) bool {
	if e == nil {
		return false
	}
	switch e.Token.Type {
	case LPAREN:
		return e.LHS.Eval(ctx)
	case AND:
		return e.LHS.Eval(ctx) && e.RHS.Eval(ctx)
	case NOT:
		return !e.LHS.Eval(ctx)
	case OR:
		return e.LHS.Eval(ctx) || e.RHS.Eval(ctx)
	case GT, GTE, LT, LTE, EQ, NEQ:
	}
	fieldname := e.LHS.Token.Literal
	userValRaw, ok := ctx.Context[fieldname]
	if !ok {
		return false
	}
	switch e.Token.Type {
	case IN, NOT_IN:
		return evalIn(userValRaw, e.RHS.List, e.Token.Type == NOT_IN)
	case EQ, NEQ, GT, GTE, LT, LTE:
		return evalCompare(userValRaw, e.RHS, e.Token.Type)
	}
	return false
}

func evalIn(userVal Context, list []*Expr, isNot bool) bool {
	found := false
	for _, item := range list {
		if compareValues(userVal, item, EQ) {
			found = true
			break
		}
	}
	if isNot {
		return !found
	}
	return found
}

func evalCompare(userVal Context, rhs *Expr, op TokenType) bool {
	return compareValues(userVal, rhs, op)
}

func compareValues(left Context, rhs *Expr, op TokenType) bool {
	if rhs.Token.Type == NUMBER {
		if left.ValueType != FieldTypeNumber {
			return false
		}
		left, ok := toFloat(left.Value)
		if !ok {
			return false
		}
		right, err := strconv.ParseFloat(rhs.Token.Literal, 64)
		if err != nil {
			return false
		}
		return compareFloat(left, right, op)
	}
	if rhs.Token.Type == BOOLEAN {
		if left.ValueType != FieldTypeBoolean {
			return false
		}
		left, ok := left.Value.(bool)
		if !ok {
			return false
		}
		right := rhs.Token.Literal == "true"
		if op == EQ {
			return left == right
		}
		if op == NEQ {
			return left != right
		}
		return false
	}
	if rhs.Token.Type == STRING {

		lVal := fmt.Sprintf("%v", left.Value)
		right := rhs.Token.Literal
		if isDate(right) {
			if left.ValueType != FieldTypeDate {
				return false
			}
			l, err1 := time.Parse("2006-01-02", lVal)
			r, err2 := time.Parse("2006-01-02", right)
			if err1 == nil && err2 == nil {
				return compareInt64(l.Unix(), r.Unix(), op)
			}
		}
		if left.ValueType != FieldTypeString {
			return false
		}
		return compareString(lVal, right, op)
	}
	return false
}

func toFloat(v interface{}) (float64, bool) {
	switch v := v.(type) {
	case int:
		return float64(v), true
	case float64:
		return v, true
	case int64:
		return float64(v), true
	}
	return 0, false
}

func isDate(t string) bool {
	_, err := time.Parse("2006-01-02", t)
	return err == nil
}

func compareString(lhs, rhs string, token TokenType) bool {
	switch token {
	case EQ:
		return lhs == rhs
	case NEQ:
		return lhs != rhs
	default:
		return false
	}
}

func compareFloat(lhs, rhs float64, token TokenType) bool {
	switch token {
	case GT:
		return lhs > rhs
	case GTE:
		return lhs >= rhs
	case LT:
		return lhs < rhs
	case LTE:
		return lhs <= rhs
	case EQ:
		return lhs == rhs
	case NEQ:
		return lhs != rhs
	default:
		return false
	}
}

func compareInt64(lhs, rhs int64, token TokenType) bool {
	switch token {
	case GT:
		return lhs > rhs
	case GTE:
		return lhs >= rhs
	case LT:
		return lhs < rhs
	case LTE:
		return lhs <= rhs
	case EQ:
		return lhs == rhs
	case NEQ:
		return lhs != rhs
	default:
		return false
	}
}

func (e *Expr) String() string {
	if e == nil {
		return ""
	}
	switch e.Token.Type {
	case STRING:
		return fmt.Sprintf("'%s'", e.Token.Literal)
	case NUMBER, IDENT, BOOLEAN:
		return e.Token.Literal
	case LBRACKET:
		parts := []string{}
		for _, item := range e.List {
			parts = append(parts, item.String())
		}
		return fmt.Sprintf("[%s]", strings.Join(parts, ", "))
	case IN:
		return fmt.Sprintf("%v IN %v", e.LHS, e.RHS)
	case NOT_IN:
		return fmt.Sprintf("%v NOT IN %v", e.LHS, e.RHS)
	default:
		if e.RHS != nil {
			return fmt.Sprintf("(%v %s %v)", e.LHS, e.Token.Literal, e.RHS)
		}
		return fmt.Sprintf("(%s %v)", e.Token.Literal, e.LHS)
	}
}
