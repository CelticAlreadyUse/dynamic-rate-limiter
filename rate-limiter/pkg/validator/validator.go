package validator

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"unicode"

	"github.com/go-playground/validator/v10"
)

type Validator struct {
	validate *validator.Validate
}

func NewValidator() *Validator {
	validate := validator.New()
	validate.RegisterTagNameFunc(func(field reflect.StructField) string {
		return field.Tag.Get("name")
	})
	return &Validator{validate: validate}
}

func (v *Validator) Var(field interface{}, tag string) map[string][]string {
	if err := v.validate.Var(field, tag); err != nil {
		return v.formatValidationError(err)
	}
	return nil
}

func (v *Validator) Struct(s interface{}) map[string][]string {
	if err := v.validate.Struct(s); err != nil {
		return v.formatValidationError(err)
	}
	return nil
}

func toJsonNamespace(ns string) string {
	if i := strings.Index(ns, "."); i >= 0 {
		ns = ns[i+1:]
	}

	parts := strings.Split(ns, ".")
	var out strings.Builder

	for i, part := range parts {
		if part == "" {
			continue
		}
		if i == 0 {
			// Lowercase first character
			runes := []rune(part)
			runes[0] = unicode.ToLower(runes[0])
			out.WriteString(string(runes))
		} else if idx, err := strconv.Atoi(part); err == nil {
			out.WriteString(fmt.Sprintf("[%d]", idx))
		} else {
			runes := []rune(part)
			runes[0] = unicode.ToLower(runes[0])
			out.WriteString(".")
			out.WriteString(string(runes))
		}
	}
	return out.String()
}

func (v *Validator) formatValidationError(err error) map[string][]string {
	errors := make(map[string][]string)
	validationErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		errors["error"] = []string{"Invalid validation error type"}
		return errors
	}

	for _, fe := range validationErrors {
		fieldLabel := fe.Field() // already uses 'name' tag thanks to RegisterTagNameFunc

		var msg string
		switch fe.Tag() {
		case "required":
			msg = fmt.Sprintf("%s is required", fieldLabel)
		case "email":
			msg = fmt.Sprintf("%s is not a valid email", fieldLabel)
		case "min":
			msg = fmt.Sprintf("%s must be at least %s", fieldLabel, fe.Param())
		case "max":
			msg = fmt.Sprintf("%s must be at most %s", fieldLabel, fe.Param())
		case "len":
			msg = fmt.Sprintf("%s must be %s characters long", fieldLabel, fe.Param())
		case "gte":
			msg = fmt.Sprintf("%s must be greater than or equal to %s", fieldLabel, fe.Param())
		case "gt":
			msg = fmt.Sprintf("%s must be greater than %s", fieldLabel, fe.Param())
		case "lte":
			msg = fmt.Sprintf("%s must be less than or equal to %s", fieldLabel, fe.Param())
		case "lt":
			msg = fmt.Sprintf("%s must be less than %s", fieldLabel, fe.Param())
		case "numeric":
			msg = fmt.Sprintf("%s must be numeric", fieldLabel)
		case "number":
			msg = fmt.Sprintf("%s must be a number", fieldLabel)
		default:
			msg = fmt.Sprintf("invalid value for %s", fieldLabel)
		}

		key := toJsonNamespace(fe.StructNamespace())
		errors[key] = append(errors[key], msg)
	}

	return errors
}