package service

import (
	"errors"

	"collection/internal/review"
)

type ReviewFlow struct {
	gateway  *review.Gateway
	accepted int
}

func NewReviewFlow(gateway *review.Gateway) *ReviewFlow {
	return &ReviewFlow{gateway: gateway}
}

// Submit 提交内容审核。
//   - 审核通过：内容变为已通过。
//   - 审核拒绝（ErrRejected）：立即返回拒绝结果，绝不重试——
//     拒绝是终态，重试只会让被拒内容借后续调用翻身。
//   - 审核临时不可用（ErrTemporary）：可重试，重试上限耗尽后返回临时错误。
func (f *ReviewFlow) Submit() error {
	for attempt := 0; attempt < 2; attempt++ {
		err := review.Normalize(f.gateway.Check())
		if err == nil {
			f.accepted++
			return nil
		}
		if errors.Is(err, review.ErrRejected) {
			// 拒绝是终态：保留原错误类型并直接返回，不进入下一轮重试。
			return err
		}
		// 非拒绝错误（如临时不可用）：继续重试。
	}
	return review.ErrTemporary
}

func (f *ReviewFlow) Accepted() int { return f.accepted }
