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
		// 关闭策略时返回真正的 nil 接口，而不是装进非空接口的 nil 指针。
		// 否则调用方 PolicyFlow.Allow 的 nil 判断无法命中，
		// 会走到 Validate 在 nil 接收者上 panic。
		return nil
	}
	return &WordValidator{Blocked: make(map[string]bool)}
}
