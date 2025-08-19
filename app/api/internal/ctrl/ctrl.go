package ctrl

import "api/internal/flow"

type Ctrls struct {
	Feature *FeatureCtrl
	Tag     *TagCtrl
	Model   *ModelCtrl
}

func NewCtrls(f *flow.Flows) *Ctrls {
	return &Ctrls{
		Feature: NewFeatureCtrl(f.FeatureCmd, f.Feature),
		Tag:     NewTagCtrl(f.TagCmd, f.Tag),
		Model:   NewModelCtrl(f.Model),
	}
}
