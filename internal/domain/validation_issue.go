package domain

type Severity string

const (
	SeverityInfo    Severity = "info"
	SeverityWarning Severity = "warning"
	SeverityError   Severity = "error"
)

type ValidationIssue struct {
	Path     string
	Code     string
	Message  string
	Severity Severity
}
type IssueList []ValidationIssue

func (i IssueList) HasErrors() bool {
	for _, x := range i {
		if x.Severity == SeverityError {
			return true
		}
	}
	return false
}
func (i IssueList) Messages() []string {
	out := make([]string, 0, len(i))
	for _, x := range i {
		out = append(out, x.Message)
	}
	return out
}
func (i IssueList) At(path string) IssueList {
	out := IssueList{}
	for _, x := range i {
		if x.Path == path {
			out = append(out, x)
		}
	}
	return out
}
