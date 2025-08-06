package password

const (
	MinimumPasswordLength1 = 8
	MinimumPasswordLength2 = 6
	MinimumPasswordLength3 = 16
)

func ValidatePassword1(password string) bool {
	return IsGreaterThanMinimumLength(password, MinimumPasswordLength1) &&
		ContainsUppercaseLetter(password) &&
		ContainsLowercaseLetter(password) &&
		ContainsNumber(password) &&
		ContainsUnderscore(password)
}

func ValidatePassword2(password string) bool {
	return IsGreaterThanMinimumLength(password, MinimumPasswordLength2) &&
		ContainsUppercaseLetter(password) &&
		ContainsLowercaseLetter(password) &&
		ContainsNumber(password)
}

func ValidatePassword3(password string) bool {
	return IsGreaterThanMinimumLength(password, MinimumPasswordLength3) &&
		ContainsUppercaseLetter(password) &&
		ContainsLowercaseLetter(password) &&
		ContainsUnderscore(password)
}
