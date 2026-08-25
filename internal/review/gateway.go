package review

import (
	"errors"
	"fmt"
)

var (
	ErrRejected  = errors.New("内容被审核拒绝")
	ErrTemporary = errors.New("审核服务暂时不可用")
)

type Gateway struct {
	Results []error
	Calls   int
}

func (g *Gateway) Check() error {
	g.Calls++
	if len(g.Results) == 0 {
		return nil
	}
	result := g.Results[0]
	g.Results = g.Results[1:]
	return result
}

func Normalize(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("review failed: %v", err)
}

func IsTemporary(err error) bool {
	return errors.Is(err, ErrTemporary)
}
