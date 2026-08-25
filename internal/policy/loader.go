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
		var validator *WordValidator
		return validator
	}
	return &WordValidator{Blocked: make(map[string]bool)}
}
