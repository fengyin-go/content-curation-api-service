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

// Normalize 包装审核返回的错误，便于上层统一日志/上报。
// 使用 %w 保留原始错误链，确保 ErrRejected / ErrTemporary 等类型
// 能被 errors.Is 正确识别——审核拒绝的结果必须保留原类型。
func Normalize(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("review failed: %w", err)
}

func IsTemporary(err error) bool {
	return errors.Is(err, ErrTemporary)
}
