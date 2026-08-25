package config

import "strings"

type Environment string

const (
	EnvironmentDevelopment Environment = "development"
	EnvironmentTest        Environment = "test"
	EnvironmentProduction  Environment = "production"
)

func ParseEnvironment(v string) Environment {
	switch Environment(strings.ToLower(v)) {
	case EnvironmentProduction:
		return EnvironmentProduction
	case EnvironmentTest:
		return EnvironmentTest
	default:
		return EnvironmentDevelopment
	}
}
func (e Environment) Production() bool { return e == EnvironmentProduction }
