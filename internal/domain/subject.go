package domain

import (
	"fmt"
	"strings"
)

type Subject struct {
	Namespace Identifier
	Name      Identifier
}

func ParseSubject(namespace, name string) (Subject, error) {
	ns, err := ParseIdentifier(namespace)
	if err != nil {
		return Subject{}, err
	}
	n, err := ParseIdentifier(name)
	if err != nil {
		return Subject{}, err
	}
	return Subject{Namespace: ns, Name: n}, nil
}
func (s Subject) String() string             { return fmt.Sprintf("%s/%s", s.Namespace, s.Name) }
func (s Subject) Matches(prefix string) bool { return strings.HasPrefix(s.String(), prefix) }
