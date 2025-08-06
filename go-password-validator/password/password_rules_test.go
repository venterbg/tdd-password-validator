package password

import "testing"

func TestIsGreaterThanMinimumLength(t *testing.T) {
	if !IsGreaterThanMinimumLength("123456789", 8) {
		t.Error("IsGreaterThanMinimumLength should return true for a password longer than the minimum length")
	}
	if IsGreaterThanMinimumLength("1234567", 8) {
		t.Error("IsGreaterThanMinimumLength should return false for a password shorter than the minimum length")
	}
}

func TestIsLessThanMaxLength(t *testing.T) {
	if !IsLessThanMaxLength("1234567", 8) {
		t.Error("IsLessThanMaxLength should return true for a password shorter than the maximum length")
	}
	if IsLessThanMaxLength("123456789", 8) {
		t.Error("IsLessThanMaxLength should return false for a password longer than the maximum length")
	}
}

func TestContainsUppercaseLetter(t *testing.T) {
	if !ContainsUppercaseLetter("A") {
		t.Error("ContainsUppercaseLetter should return true for a password with an uppercase letter")
	}
	if ContainsUppercaseLetter("a") {
		t.Error("ContainsUppercaseLetter should return false for a password without an uppercase letter")
	}
}

func TestContainsLowercaseLetter(t *testing.T) {
	if !ContainsLowercaseLetter("a") {
		t.Error("ContainsLowercaseLetter should return true for a password with a lowercase letter")
	}
	if ContainsLowercaseLetter("A") {
		t.Error("ContainsLowercaseLetter should return false for a password without a lowercase letter")
	}
}

func TestContainsNumber(t *testing.T) {
	if !ContainsNumber("1") {
		t.Error("ContainsNumber should return true for a password with a number")
	}
	if ContainsNumber("a") {
		t.Error("ContainsNumber should return false for a password without a number")
	}
}

func TestContainsUnderscore(t *testing.T) {
	if !ContainsUnderscore("_") {
		t.Error("ContainsUnderscore should return true for a password with an underscore")
	}
	if ContainsUnderscore("a") {
		t.Error("ContainsUnderscore should return false for a password without an underscore")
	}
}
