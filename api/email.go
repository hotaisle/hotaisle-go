package api

import "strings"

// Email is a lowercase mailbox address without a display name. Parse formatted
// addresses before constructing an Email; normalization does not validate syntax.
// swagger:strfmt email
type Email string

func NewEmail(address string) Email {
	return Email(strings.ToLower(address))
}

func (e Email) String() string {
	return string(e)
}

// UnmarshalText canonicalizes mailbox fields decoded from JSON strings.
func (e *Email) UnmarshalText(text []byte) error {
	*e = NewEmail(string(text))
	return nil
}
