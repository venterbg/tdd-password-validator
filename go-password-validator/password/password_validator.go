package password

import (
	"fmt"
	"regexp"
)

type PasswordValidator struct {
	password string
	messages []string
}

func NewPasswordValidator(password string) *PasswordValidator {
	return &PasswordValidator{password: password}
}

func (v *PasswordValidator) IsGreaterThanMinimumLength(minimumLength int) *PasswordValidator {
	if len(v.password) < minimumLength {
		v.messages = append(v.messages, fmt.Sprintf("Password must be at least %d characters long", minimumLength))
	}
	return v
}

func (v *PasswordValidator) IsLessThanMaxLength(maximumLength int) *PasswordValidator {
	if len(v.password) > maximumLength {
		v.messages = append(v.messages, fmt.Sprintf("Password must be less than %d characters long", maximumLength))
	}
	return v
}

func (v *PasswordValidator) ContainsUppercaseLetter() *PasswordValidator {
	match, _ := regexp.MatchString(`[A-Z]`, v.password)
	if !match {
		v.messages = append(v.messages, "Password must contain at least one capital letter")
	}
	return v
}

func (v *PasswordValidator) ContainsLowercaseLetter() *PasswordValidator {
	match, _ := regexp.MatchString(`[a-z]`, v.password)
	if !match {
		v.messages = append(v.messages, "Password must contain at least one lowercase letter")
	}
	return v
}

func (v *PasswordValidator) ContainsNumber() *PasswordValidator {
	match, _ := regexp.MatchString(`[0-9]`, v.password)
	if !match {
		v.messages = append(v.messages, "Password must contain at least one number")
	}
	return v
}

func (v *PasswordValidator) ContainsSpecialCharacter(s string) *PasswordValidator {
	match, _ := regexp.MatchString(fmt.Sprintf(`[%s]`, regexp.QuoteMeta(s)), v.password)
	if !match {
		v.messages = append(v.messages, "Password must contain at least one special character")
	}
	return v
}

func (v *PasswordValidator) Validate() []string {
	return v.messages
}
