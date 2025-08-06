package password

import "testing"

func TestValidatePassword1(t *testing.T) {
	if !ValidatePassword1("123456789Aa_") {
		t.Error("ValidatePassword1 should return true for a valid password")
	}
	if ValidatePassword1("123456789Aa") {
		t.Error("ValidatePassword1 should return false for an invalid password")
	}
}

func TestValidatePassword2(t *testing.T) {
	if !ValidatePassword2("123456789Aa") {
		t.Error("ValidatePassword2 should return true for a valid password")
	}
	if ValidatePassword2("12345") {
		t.Error("ValidatePassword2 should return false for an invalid password")
	}
}

func TestValidatePassword3(t *testing.T) {
	if !ValidatePassword3("123456789111111Aa_") {
		t.Error("ValidatePassword3 should return true for a valid password")
	}
	if ValidatePassword3("123456789") {
		t.Error("ValidatePassword3 should return false for an invalid password")
	}
}
