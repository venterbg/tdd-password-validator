package password

import "regexp"

func IsGreaterThanMinimumLength(password string, minimumPasswordLength int) bool {
	return len(password) > minimumPasswordLength
}

func IsLessThanMaxLength(password string, maximumPasswordLength int) bool {
	return len(password) < maximumPasswordLength
}

func ContainsUppercaseLetter(password string) bool {
	match, _ := regexp.MatchString(`[A-Z]`, password)
	return match
}

func ContainsLowercaseLetter(password string) bool {
	match, _ := regexp.MatchString(`[a-z]`, password)
	return match
}

func ContainsNumber(password string) bool {
	match, _ := regexp.MatchString(`[0-9]`, password)
	return match
}

func ContainsUnderscore(password string) bool {
	match, _ := regexp.MatchString(`[_]`, password)
	return match
}
