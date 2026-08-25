package domain

import (
	"fmt"
	"regexp"
	"strings"
)

var identifierPattern = regexp.MustCompile("^[a-z][a-z0-9._-]{1,119}$")

type Identifier string

func ParseIdentifier(v string) (Identifier, error) {
	v = strings.TrimSpace(v)
	if !identifierPattern.MatchString(v) {
		return "", fmt.Errorf("%w: invalid identifier %q", ErrInvalid, v)
	}
	return Identifier(v), nil
}
func (i Identifier) String() string                    { return string(i) }
func (i Identifier) Qualified(child Identifier) string { return i.String() + "/" + child.String() }
