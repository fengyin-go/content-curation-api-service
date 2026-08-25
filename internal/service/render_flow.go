package service

import "collection/internal/render"

type RenderFlow struct {
	factory *render.Factory
}

func NewRenderFlow(factory *render.Factory) *RenderFlow {
	return &RenderFlow{factory: factory}
}

func (f *RenderFlow) Render(bodies []string) error {
	for _, body := range bodies {
		resource, err := f.factory.Open()
		if err != nil {
			return err
		}
		if body == "fail" {
			resource.Close()
			return render.ErrRender
		}
		resource.Close()
	}
	return nil
}
