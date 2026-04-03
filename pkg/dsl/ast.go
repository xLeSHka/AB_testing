package dsl

import (
	"fmt"
	"time"
)

//nolint:cyclop
func ValidateSemantics(expr *Expr, allowedFields *TargetingField) []DslError {
	var errors []DslError
	validateNode(expr, allowedFields, &errors)
	return errors
}

func validateNode(expr *Expr, allowedFields *TargetingField, errors *[]DslError) {
	if expr == nil {
		return
	}

	switch expr.Token.Type {
	case AND, OR:
		validateNode(expr.LHS, allowedFields, errors)
		validateNode(expr.RHS, allowedFields, errors)
	case LPAREN, NOT:
		validateNode(expr.LHS, allowedFields, errors)
	case GT, GTE, LT, LTE, EQ, NEQ, IN, NOT_IN:
		validateComparison(expr, allowedFields, errors)
	}
}

func validateComparison(expr *Expr, allowedFields *TargetingField, errors *[]DslError) {
	rhs := expr.RHS
	op := expr.Token.Type
	fieldName := expr.LHS.Token.Literal
	expectedType, exists := allowedFields.Fields[fieldName]
	if !exists {
		*errors = append(*errors, DslError{
			Message:  fmt.Sprintf("неизвестное поле: '%s'", fieldName),
			Position: &expr.LHS.Token.Position,
		})
		return
	}
	if op == IN || op == NOT_IN {
		if rhs.Token.Type != LBRACKET {
			*errors = append(*errors, DslError{
				Message:  fmt.Sprintf("оператор %s требует массив", op),
				Position: &expr.Token.Position,
			})
		}
		for _, item := range rhs.List {
			checkTypeMatch(fieldName, expectedType, item, op, errors)
		}
		return
	}
	checkTypeMatch(fieldName, expectedType, rhs, op, errors)
}

func checkTypeMatch(fieldName string, expected FieldType, value *Expr, op TokenType, errors *[]DslError) {
	valToken := value.Token

	switch expected {
	case FieldTypeString:
		if valToken.Type != STRING {
			addMismatchError(fieldName, "string", valToken.Literal, errors, value.Token.Position)
		}
	case FieldTypeNumber:
		if valToken.Type != NUMBER {
			addMismatchError(fieldName, "number", valToken.Literal, errors, value.Token.Position)
		}
	case FieldTypeBoolean:
		if valToken.Type != BOOLEAN {
			addMismatchError(fieldName, "boolean", valToken.Literal, errors, value.Token.Position)
		}
		if isInequality(op) {
			addOpError(fieldName, "boolean", op, errors)
		}
	case FieldTypeDate:
		if valToken.Type != STRING {
			addMismatchError(fieldName, "date", valToken.Literal, errors, value.Token.Position)
		}
		if _, err := time.Parse("2006-01-02", valToken.Literal); err != nil {
			*errors = append(*errors, DslError{
				Message:  fmt.Sprintf("поле '%s' ожидает дату формата YYYY-MM-DD, получено '%s'", fieldName, valToken.Literal),
				Position: &valToken.Position,
			})
		}
	}
}

func isInequality(op TokenType) bool {
	return op == GT || op == GTE || op == LT || op == LTE
}

func addMismatchError(fieldName, expected, got string, errors *[]DslError, position int) {
	*errors = append(*errors, DslError{
		Message:  fmt.Sprintf("поле '%s' ожидает тип %s, получено %s", fieldName, expected, got),
		Position: &position,
	})
}

func addOpError(fieldName, typeName string, op TokenType, errors *[]DslError) {
	*errors = append(*errors, DslError{
		Message: fmt.Sprintf("оператор '%s' не применим к типу %s для поля %s", op, typeName, fieldName),
	})
}
