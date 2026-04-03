package dsl

import "strings"

func ExtractTargetingTokens(targeting string) map[string]struct{} {
	tokens := make(map[string]struct{})
	if strings.TrimSpace(targeting) == "" {
		return tokens
	}

	ast, err := Parse(targeting, nil)
	if err != nil {
		return tokens
	}

	walkExpr(ast, tokens)
	return tokens
}

func walkExpr(expr *Expr, out map[string]struct{}) {
	if expr == nil {
		return
	}

	switch expr.Token.Type {
	case AND, OR:
		walkExpr(expr.LHS, out)
		walkExpr(expr.RHS, out)

	case NOT:
		walkExpr(expr.LHS, out)

	case LPAREN:
		walkExpr(expr.LHS, out)

	case GT, GTE, LT, LTE, EQ, NEQ:
		extractIdent(expr.LHS, out)
		extractValue(expr.RHS, out)

	case IN, NOT_IN:
		extractIdent(expr.LHS, out)
		if expr.RHS != nil {
			for _, item := range expr.RHS.List {
				extractValue(item, out)
			}
		}
	}
}

func extractIdent(expr *Expr, out map[string]struct{}) {
	if expr == nil {
		return
	}
	if expr.Token.Type == IDENT {
		out[strings.ToLower(expr.Token.Literal)] = struct{}{}
	}
}

func extractValue(expr *Expr, out map[string]struct{}) {
	if expr == nil {
		return
	}
	switch expr.Token.Type {
	case STRING:
		v := strings.ToLower(strings.TrimSpace(expr.Token.Literal))
		if v != "" {
			out[v] = struct{}{}
		}
	case NUMBER, BOOLEAN:
		out[expr.Token.Literal] = struct{}{}
	}
}
