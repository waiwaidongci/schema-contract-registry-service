package domain

import "fmt"

type ReferenceKey struct {
	Namespace string
	Name      string
	Version   int
}

func (k ReferenceKey) String() string { return fmt.Sprintf("%s/%s@%d", k.Namespace, k.Name, k.Version) }
func (k ReferenceKey) Validate() error {
	if k.Namespace == "" || k.Name == "" || k.Version < 1 {
		return fmt.Errorf("invalid reference key")
	}
	return nil
}
func (r Reference) Key() ReferenceKey {
	return ReferenceKey{Namespace: r.Namespace, Name: r.Name, Version: r.Version}
}
