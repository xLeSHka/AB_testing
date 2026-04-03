package dsl

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEvaluate(t *testing.T) {
	type TestCase struct {
		Name           string
		Expression     string
		UserContext    map[string]interface{}
		TargetingField TargetingField
		ExpectedResult bool
	}
	tests := []TestCase{
		{
			Name:       "Pass targeting",
			Expression: `NOT (age == 30 AND gender != 'female') OR age IN [20, 11, 22] AND date == '2022-11-22'`,
			UserContext: map[string]interface{}{
				"age":    20,
				"date":   "2022-11-22",
				"gender": "male",
			},
			ExpectedResult: true,
			TargetingField: TargetingField{
				Fields: map[string]FieldType{
					"age":    FieldTypeNumber,
					"date":   FieldTypeDate,
					"gender": FieldTypeString,
				},
			},
		},
		{
			Name:       "Pass targeting",
			Expression: `platform == 'ios' AND gender != 'female' AND age IN [20, 11, 22]`,
			UserContext: map[string]interface{}{
				"platform": "ios",
				"age":      20,
				"gender":   "male",
			},
			ExpectedResult: true,
			TargetingField: TargetingField{
				Fields: map[string]FieldType{
					"platform": FieldTypeString,
					"age":      FieldTypeNumber,
					"gender":   FieldTypeString,
				},
			},
		},
		{
			Name:       "Pass targeting",
			Expression: `platform == 'ios' AND decimal NOT IN [1.1,1.2] AND gender != 'female' AND age IN [20, 11, 22] AND mobile == true AND is == false`,
			UserContext: map[string]interface{}{
				"platform": "ios",
				"age":      20,
				"gender":   "male",
				"mobile":   true,
				"is":       false,
				"decimal":  1.3,
			},
			ExpectedResult: true,
			TargetingField: TargetingField{
				Fields: map[string]FieldType{
					"platform": FieldTypeString,
					"age":      FieldTypeNumber,
					"gender":   FieldTypeString,
					"mobile":   FieldTypeBoolean,
					"is":       FieldTypeBoolean,
					"decimal":  FieldTypeNumber,
				},
			},
		},
		{
			Name:       "Not pass targeting",
			Expression: `platform == 'windows' AND gender NOT IN ['female','helicopter'] OR age IN [12, 11, 22] AND age > 10 AND age < 10 AND age <= 10 AND age >= 10`,
			UserContext: map[string]interface{}{
				"platform": "ios",
				"age":      20,
				"gender":   "male",
			},
			ExpectedResult: false,
			TargetingField: TargetingField{
				Fields: map[string]FieldType{
					"platform": FieldTypeString,
					"age":      FieldTypeNumber,
					"gender":   FieldTypeString,
				},
			},
		},
		{
			Name:       "Not pass targeting 2",
			Expression: `platform == 'windows' AND gender > 'female' OR age IN [12, 11, 22]`,
			UserContext: map[string]interface{}{
				"platform": "ios",
				"age":      20,
				"gender":   "male",
			},
			ExpectedResult: false,
			TargetingField: TargetingField{
				Fields: map[string]FieldType{
					"platform": FieldTypeString,
					"age":      FieldTypeNumber,
					"gender":   FieldTypeString,
				},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) {
			userContext, err := MapToTransaction(test.UserContext, &test.TargetingField)
			assert.Nil(t, err)
			ast, err := Parse(test.Expression, &test.TargetingField)
			assert.Nil(t, err)
			res := Evaluate(ast, userContext)
			assert.Equal(t, test.ExpectedResult, res)
		})
	}
}

func TestParse(t *testing.T) {
	type TestCase struct {
		Name           string
		Expression     string
		ExpectedResult bool
		TargetingField TargetingField
		ExpectErr      bool
	}
	tests := []TestCase{
		{
			Name:           "Pass parsing",
			Expression:     "platform == 'ios' AND gender != 'female' AND age IN [20, 11, 22]",
			ExpectedResult: true,
			TargetingField: TargetingField{
				Fields: map[string]FieldType{
					"platform": FieldTypeString,
					"age":      FieldTypeNumber,
					"gender":   FieldTypeString,
				},
			},
			ExpectErr: false,
		},
		{
			Name:           "Pass parsing",
			Expression:     "platform == 'ios' AND gender != 'female' AND age IN [12, 11, 22] AND NOT age == 10 OR age <= 30",
			ExpectedResult: true,
			TargetingField: TargetingField{
				Fields: map[string]FieldType{
					"platform": FieldTypeString,
					"age":      FieldTypeNumber,
					"gender":   FieldTypeString,
				},
			},
			ExpectErr: false,
		},
		{
			Name:           "Not pass targeting",
			Expression:     "platform == 'windows' AND gender == 'female' OR age IN ['12','11','22']",
			ExpectedResult: false,
			TargetingField: TargetingField{
				Fields: map[string]FieldType{
					"platform": FieldTypeString,
					"age":      FieldTypeNumber,
					"gender":   FieldTypeString,
				},
			},
			ExpectErr: true,
		},
		{
			Name:           "Not pass targeting",
			Expression:     "platform == 'windows' AND gender == 'female' OR age IN [12, 11, 22]",
			ExpectedResult: false,
			TargetingField: TargetingField{
				Fields: map[string]FieldType{
					"platform": FieldTypeString,
					"age":      FieldTypeNumber,
				},
			},
			ExpectErr: true,
		},
		{
			Name:           "Not pass parsing",
			Expression:     "platform == 'windows' AND gender == 'female' OR age IN [12, 11, 22]",
			ExpectedResult: false,
			TargetingField: TargetingField{
				Fields: map[string]FieldType{
					"age": FieldTypeNumber,
				},
			},
			ExpectErr: true,
		},
		{
			Name:           "Not pass parsing",
			Expression:     "platform  'windows'",
			ExpectedResult: false,
			TargetingField: TargetingField{
				Fields: map[string]FieldType{
					"platform": FieldTypeString,
				},
			},
			ExpectErr: true,
		},
	}
	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) {
			_, err := Parse(test.Expression, &test.TargetingField)
			if test.ExpectErr {
				assert.NotNil(t, err)
			} else {
				assert.Nil(t, err)
			}
		})
	}
}

func TestMapToTransaction(t *testing.T) {
	type TestCase struct {
		Name           string
		UserContext    map[string]interface{}
		TargetingField TargetingField
		ExpectErr      bool
	}
	tests := []TestCase{
		{
			Name:      "Normal map",
			ExpectErr: false,
			UserContext: map[string]interface{}{
				"platform": "ios",
				"age":      20,
				"gender":   "male",
			},
			TargetingField: TargetingField{
				Fields: map[string]FieldType{
					"platform": FieldTypeString,
					"age":      FieldTypeNumber,
					"gender":   FieldTypeString,
				},
			},
		},
		{
			Name:      "User not necessary field",
			ExpectErr: false,
			UserContext: map[string]interface{}{
				"platform": "ios",
				"age":      20,
				"gender":   "male",
			},
			TargetingField: TargetingField{
				Fields: map[string]FieldType{
					"age":    FieldTypeNumber,
					"gender": FieldTypeString,
				},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) {
			_, err := MapToTransaction(test.UserContext, &test.TargetingField)
			if test.ExpectErr {
				assert.NotNil(t, err)
			} else {
				assert.Nil(t, err)
			}
		})
	}
}
