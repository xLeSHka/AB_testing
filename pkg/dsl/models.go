package dsl

import (
	"fmt"
	"time"
)

type FieldType string

const (
	FieldTypeString  FieldType = "string"
	FieldTypeNumber  FieldType = "number"
	FieldTypeDate    FieldType = "date"
	FieldTypeBoolean FieldType = "bool"
)

type TargetingField struct {
	Fields map[string]FieldType
}

type UserContext struct {
	Context map[string]Context
}
type Context struct {
	Value     interface{}
	ValueType FieldType
}

func MapToTransaction(userContext map[string]interface{}, allowedFields *TargetingField) (*UserContext, error) {
	ctx := UserContext{
		Context: make(map[string]Context),
	}
	for k, v := range userContext {
		t, ok := allowedFields.Fields[k]
		if !ok {
			continue
		}
		switch t {
		case FieldTypeBoolean:
			if _, ok := v.(bool); !ok {
				return nil, fmt.Errorf("field %s must be bool", k)
			}
			ctx.Context[k] = Context{
				Value:     v,
				ValueType: FieldTypeBoolean,
			}
		case FieldTypeString:
			if _, ok := v.(string); !ok {
				return nil, fmt.Errorf("field %s must be string", k)
			}
			ctx.Context[k] = Context{
				Value:     v,
				ValueType: FieldTypeString,
			}
		case FieldTypeDate:
			_, err := time.Parse("2006-01-02", v.(string))
			if err != nil {
				return nil, fmt.Errorf("field %s must be string", k)
			}
			ctx.Context[k] = Context{
				Value:     v,
				ValueType: FieldTypeDate,
			}
		case FieldTypeNumber:
			switch v.(type) {
			case int, int64, float64:
			default:
				return nil, fmt.Errorf("value type must be int or float64")

			}
			ctx.Context[k] = Context{
				Value:     v,
				ValueType: FieldTypeNumber,
			}
		}
	}

	return &ctx, nil
}
