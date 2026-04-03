package dsl

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/go-faster/errors"
)

type DslError struct {
	Message  string  `json:"message"`
	Position *int    `json:"position,omitempty"`
	Near     *string `json:"near,omitempty"`
}
type Parser struct {
	lexer *Lexer
	input string
	cur   Token
}

func Evaluate(ast *Expr, context *UserContext) bool {
	return ast.Eval(context)
}

func Parse(expression string, allowedFields *TargetingField) (*Expr, error) {
	p := NewParser(expression)
	ast, err := p.Parse()
	if err != nil {
		return nil, fmt.Errorf("err: %s, pos: %v, near: %v", err.Message, *err.Position, *err.Near)
	}

	if allowedFields != nil {
		dslErrors := ValidateSemantics(ast, allowedFields)
		if len(dslErrors) > 0 {
			builder := strings.Builder{}
			for _, dslError := range dslErrors {
				builder.WriteString(dslError.Message)
			}
			return nil, errors.New(builder.String())
		}
	}
	return ast, nil
}

func NewParser(input string) *Parser {
	l := NewLexer(input)
	p := &Parser{lexer: l, input: input}
	p.next()
	return p
}

func (p *Parser) next() {
	p.cur = p.lexer.NextToken()
}

func (p *Parser) parseError(msg string) *DslError {
	pos := p.cur.Position

	start := pos - 2
	if start < 0 {
		start = 0
	}

	end := pos + 3
	if end > len(p.input) {
		end = len(p.input)
	}

	near := p.input[start:end]

	return &DslError{
		Message:  msg,
		Position: &pos,
		Near:     &near,
	}
}

func (p *Parser) checkIllegal() *DslError {
	if p.cur.Type == ILLEGAL {
		msg := p.cur.Literal
		if !strings.Contains(msg, " ") && (strings.Count(msg, ".") > 1) {
			return p.parseError("неверный формат числа: " + msg)
		}
		return p.parseError("недопустимый символ: " + msg)
	}
	return nil
}

func (p *Parser) Parse() (*Expr, *DslError) {
	if err := p.checkIllegal(); err != nil {
		return nil, err
	}
	if p.cur.Type == EOF {
		return nil, p.parseError("пустое выражение")
	}
	expr, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	if p.cur.Type != EOF {
		if err := p.checkIllegal(); err != nil {
			return nil, err
		}
		return nil, p.parseError(fmt.Sprintf("лишний ввод перед '%s'", p.cur.Literal))
	}
	return expr, nil
}

func (p *Parser) parseOr() (*Expr, *DslError) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}

	for p.cur.Type == OR {
		op := p.cur
		p.next()
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		left = &Expr{LHS: left, RHS: right, Token: op}
	}
	return left, nil
}

func (p *Parser) parseAnd() (*Expr, *DslError) {
	left, err := p.parseFactor()
	if err != nil {
		return nil, err
	}

	for p.cur.Type == AND {
		op := p.cur
		p.next()
		right, err := p.parseFactor()
		if err != nil {
			return nil, err
		}
		left = &Expr{LHS: left, RHS: right, Token: op}
	}
	return left, nil
}

func (p *Parser) parseFactor() (*Expr, *DslError) {
	if err := p.checkIllegal(); err != nil {
		return nil, err
	}
	if p.cur.Type == NOT {
		op := p.cur
		p.next()
		inner, err := p.parseFactor()
		if err != nil {
			return nil, err
		}
		return &Expr{LHS: inner, Token: op}, nil
	}

	if p.cur.Type == LPAREN {
		lp := p.cur
		p.next()
		expr, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		if p.cur.Type != RPAREN {
			return nil, p.parseError(fmt.Sprintf("ожидалась ) перед '%s'", p.cur.Literal))
		}
		p.next()
		return &Expr{
			Token: lp,
			LHS:   expr,
		}, nil
	}

	return p.parseComparison()
}

func (p *Parser) parseComparison() (*Expr, *DslError) {
	if err := p.checkIllegal(); err != nil {
		return nil, err
	}
	if p.cur.Type != IDENT {
		return nil, p.parseError(fmt.Sprintf("ожидалось поле перед '%s'", p.cur.Literal))
	}

	field := &Expr{Token: p.cur}
	p.next()
	if !isComparisonOperator(p.cur.Type) {
		if err := p.checkIllegal(); err != nil {
			return nil, err
		}
		return nil, p.parseError(fmt.Sprintf("ожидался оператор после '%s'", field.Token.Literal))
	}

	op := p.cur
	p.next()

	var value *Expr
	var err *DslError
	if op.Type == IN || op.Type == NOT_IN {
		if p.cur.Type != LBRACKET {
			return nil, p.parseError(fmt.Sprintf("ожидаля массив после '%s'", op.Literal))
		}
		value, err = p.parseArray()
		if err != nil {
			return nil, err
		}

	} else {
		value, err = p.parseValue()
		if err != nil {
			return nil, err
		}
	}

	return &Expr{
		Token: op,
		RHS:   value,
		LHS:   field,
	}, nil
}

func (p *Parser) parseArray() (*Expr, *DslError) {
	token := p.cur
	p.next()
	list := &Expr{Token: token, List: []*Expr{}}
	if p.cur.Type == RBRACKET {
		p.next()
		return list, nil
	}
	for {
		elem, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		list.List = append(list.List, elem)
		if p.cur.Type == RBRACKET {
			p.next()
			break
		}
		if p.cur.Type == COMMA {
			p.next()
			continue
		}
		return nil, p.parseError(fmt.Sprintf("ожидалось , или ] в массиве, получено '%s'", p.cur.Literal))
	}
	return list, nil
}

func (p *Parser) parseValue() (*Expr, *DslError) {
	switch p.cur.Type {
	case NUMBER:
		_, err := strconv.ParseFloat(p.cur.Literal, 64)
		if err != nil {
			return nil, p.parseError(fmt.Sprintf("неверное число '%s'", p.cur.Literal))
		}
		val := &Expr{Token: p.cur}
		p.next()
		return val, nil
	case STRING:
		val := &Expr{Token: p.cur}
		p.next()
		return val, nil
	case BOOLEAN:
		val := &Expr{Token: p.cur}
		p.next()
		return val, nil
	default:
		return nil, p.parseError(fmt.Sprintf("ожидалось число, строка или bool, получено '%s'", p.cur.Literal))
	}
}

func isComparisonOperator(t TokenType) bool {
	switch t {
	case GT, GTE, LT, LTE, EQ, NEQ, IN, NOT_IN:
		return true
	}
	return false
}
