package password

import (
	"strings"
	"testing"
)

func TestPasswordValidator_Validate_Success(t *testing.T) {
	validator := NewPasswordValidator("123456789Aa_")
	result := validator.
		IsGreaterThanMinimumLength(8).
		IsLessThanMaxLength(20).
		ContainsUppercaseLetter().
		ContainsLowercaseLetter().
		ContainsNumber().
		ContainsSpecialCharacter("_").
		Validate()

	if len(result) != 0 {
		t.Errorf("Expected 0 messages, but got %d", len(result))
	}
}

func TestPasswordValidator_Validate_Failure(t *testing.T) {
	validator := NewPasswordValidator("")
	result := validator.
		IsGreaterThanMinimumLength(8).
		ContainsUppercaseLetter().
		ContainsLowercaseLetter().
		ContainsNumber().
		ContainsSpecialCharacter("_").
		Validate()

	if len(result) != 5 {
		t.Errorf("Expected 5 messages, but got %d", len(result))
	}
}

func TestPasswordValidator_IsGreaterThanMinimumLength_Failure(t *testing.T) {
	validator := NewPasswordValidator("1234567")
	result := validator.
		IsGreaterThanMinimumLength(8).
		Validate()

	if len(result) != 1 || !strings.Contains(result[0], "at least 8 characters long") {
		t.Errorf("Expected 1 message about minimum length, but got %v", result)
	}
}

func TestPasswordValidator_IsLessThanMaxLength_Failure(t *testing.T) {
	validator := NewPasswordValidator("12345678901234567890")
	result := validator.
		IsLessThanMaxLength(16).
		Validate()

	if len(result) != 1 || !strings.Contains(result[0], "less than 16 characters long") {
		t.Errorf("Expected 1 message about maximum length, but got %v", result)
	}
}

func TestPasswordValidator_ContainsUppercaseLetter_Failure(t *testing.T) {
	validator := NewPasswordValidator("nouppercase")
	result := validator.
		ContainsUppercaseLetter().
		Validate()

	if len(result) != 1 || !strings.Contains(result[0], "one capital letter") {
		t.Errorf("Expected 1 message about uppercase letter, but got %v", result)
	}
}

func TestPasswordValidator_ContainsLowercaseLetter_Failure(t *testing.T) {
	validator := NewPasswordValidator("NOLOWERCASE")
	result := validator.
		ContainsLowercaseLetter().
		Validate()

	if len(result) != 1 || !strings.Contains(result[0], "one lowercase letter") {
		t.Errorf("Expected 1 message about lowercase letter, but got %v", result)
	}
}

func TestPasswordValidator_ContainsNumber_Failure(t *testing.T) {
	validator := NewPasswordValidator("nonumber")
	result := validator.
		ContainsNumber().
		Validate()

	if len(result) != 1 || !strings.Contains(result[0], "one number") {
		t.Errorf("Expected 1 message about number, but got %v", result)
	}
}

func TestPasswordValidator_ContainsSpecialCharacter_Failure(t *testing.T) {
	validator := NewPasswordValidator("nospecial")
	result := validator.
		ContainsSpecialCharacter("!@#$").
		Validate()

	if len(result) != 1 || !strings.Contains(result[0], "one special character") {
		t.Errorf("Expected 1 message about special character, but got %v", result)
	}
}
