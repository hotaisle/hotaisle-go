package api

import (
	"fmt"
	"strings"
	"unicode"
)

const (
	MaxDisplayNameBytes = 100
	MaxTeamHandleBytes  = 100
	MaxDescriptionBytes = 200
)

func (t *Team) Validate() error {
	if err := validatePlainText("/name", "Team name", t.Name, 1, MaxDisplayNameBytes); err != nil {
		return err
	}
	if err := ValidateTeamHandle(t.Handle); err != nil {
		return err
	}
	return validatePlainText("/description", "Team description", t.Description, 0, MaxDescriptionBytes)
}

func (t *TeamUpdate) Validate() error {
	if t.Name != nil {
		if err := validatePlainText("/name", "Team name", *t.Name, 1, MaxDisplayNameBytes); err != nil {
			return err
		}
	}
	if t.Handle != nil {
		if err := ValidateTeamHandle(*t.Handle); err != nil {
			return err
		}
	}
	if t.Description != nil {
		return validatePlainText("/description", "Team description", *t.Description, 0, MaxDescriptionBytes)
	}
	return nil
}

func (u *UserUpdate) Validate() error {
	return ValidateDisplayName(u.Name)
}

func (u *VirtualMachineUpdate) Validate() error {
	if u.Description == nil {
		return nil
	}
	return validatePlainText("/description", "Virtual machine description", *u.Description, 0, MaxDescriptionBytes)
}

func (u *BareMetalServerUpdate) Validate() error {
	if u.Description == nil {
		return nil
	}
	return validatePlainText("/description", "Bare metal server description", *u.Description, 0, MaxDescriptionBytes)
}

func ValidateDisplayName(name string) error {
	return validatePlainText("/name", "Name", name, 1, MaxDisplayNameBytes)
}

// ValidateTeamHandle validates that handle is 1-MaxTeamHandleBytes lowercase ASCII
// letters, numbers, hyphens, or underscores, starting and ending with an alphanumeric character.
func ValidateTeamHandle(handle string) error {
	if !validTeamHandle(handle) {
		return &FieldError{
			Pointer: "/handle",
			Detail: fmt.Sprintf(
				"Team handle must be 1-%d lowercase letters, numbers, hyphens, or underscores", MaxTeamHandleBytes,
			),
		}
	}
	return nil
}

func validatePlainText(pointer, field, value string, minimum, maximum int) error {
	if len(value) < minimum {
		return &FieldError{Pointer: pointer, Detail: field + " cannot be empty"}
	}
	if len(value) > maximum {
		return &FieldError{
			Pointer: pointer,
			Detail:  fmt.Sprintf("%s exceeds maximum length of %d bytes", field, maximum),
		}
	}
	if minimum > 0 && strings.TrimSpace(value) == "" {
		return &FieldError{Pointer: pointer, Detail: field + " cannot be blank"}
	}
	for _, r := range value {
		if unicode.IsControl(r) || isBidirectionalControl(r) {
			return &FieldError{Pointer: pointer, Detail: field + " contains unsupported control characters"}
		}
	}
	return nil
}

func validTeamHandle(handle string) bool {
	if len(handle) == 0 || len(handle) > MaxTeamHandleBytes || !isLowerASCIIAlphaNumeric(handle[0]) ||
		!isLowerASCIIAlphaNumeric(handle[len(handle)-1]) {
		return false
	}
	for i := 1; i < len(handle)-1; i++ {
		if !isLowerASCIIAlphaNumeric(handle[i]) && handle[i] != '-' && handle[i] != '_' {
			return false
		}
	}
	return true
}

func isLowerASCIIAlphaNumeric(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= '0' && b <= '9'
}

func isBidirectionalControl(r rune) bool {
	return r == '\u061c' || r == '\u200e' || r == '\u200f' ||
		r >= '\u202a' && r <= '\u202e' || r >= '\u2066' && r <= '\u2069'
}
