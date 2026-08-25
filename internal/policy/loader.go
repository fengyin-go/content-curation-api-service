package policy

type Validator interface {
	Validate(string) bool
}

type WordValidator struct {
	Blocked map[string]bool
}

func (v *WordValidator) Validate(word string) bool {
	return !v.Blocked[word]
}

func Load(enabled bool) Validator {
	if !enabled {
		return nil
	}
	return &WordValidator{Blocked: make(map[string]bool)}
}
