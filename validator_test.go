package validator

import (
	"reflect"
	"testing"
)

func TestDynamicStructValidationCache(t *testing.T) {
	validate := New() // Initialize the validator

	// Define two different sets of tags for the same struct layout
	type1 := reflect.StructOf([]reflect.StructField{
		{
			Name: "Value",
			Type: reflect.TypeOf(""),
			Tag:  `validate:"required,email"`,
		},
	})

	type2 := reflect.StructOf([]reflect.StructField{
		{
			Name: "Value",
			Type: reflect.TypeOf(""),
			Tag:  `validate:"required,numeric"`,
		},
	})

	// Instance 1: Should validate as an email
	inst1 := reflect.New(type1).Elem()
	inst1.FieldByName("Value").SetString("not-an-email")
	err1 := validate.Struct(inst1.Interface())
	if err1 == nil {
		t.Error("Expected validation error for invalid email on inst1, got nil")
	}

	// Instance 2: Should validate as numeric
	inst2 := reflect.New(type2).Elem()
	inst2.FieldByName("Value").SetString("12345")
	err2 := validate.Struct(inst2.Interface())
	if err2 != nil {
		t.Errorf("Expected inst2 (numeric '12345') to pass validation, got error: %v", err2)
	}

	// Instance 2 with invalid input: Should fail numeric validation, not email validation
	inst2Invalid := reflect.New(type2).Elem()
	inst2Invalid.FieldByName("Value").SetString("abc")
	err3 := validate.Struct(inst2Invalid.Interface())
	if err3 == nil {
		t.Error("Expected validation error for non-numeric value on inst2, got nil")
	}
}

func TestStaticStructValidation(t *testing.T) {
	validate := New()

	type User struct {
		Email string `validate:"required,email"`
		Age   string `validate:"numeric"`
	}

	u1 := User{Email: "test@example.com", Age: "25"}
	if err := validate.Struct(u1); err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	u2 := User{Email: "invalid-email", Age: "abc"}
	if err := validate.Struct(u2); err == nil {
		t.Error("Expected validation errors, got nil")
	}
}