package longcliwork

import "context"

type soloCodeBusiness struct{}

var SoloCodeBusiness = &soloCodeBusiness{}

func init() {
	RegisterWorkHandler("solo-coder2", SoloCodeBusiness)
}

func (b *soloCodeBusiness) CreateTask(ctx context.Context, workHome string, taskId int64) error {
	return nil
}

func (b *soloCodeBusiness) DeleteTask(ctx context.Context, workHome string, taskId int64) error {
	return nil
}

func (b *soloCodeBusiness) SubmitTask(ctx context.Context, workHome string, taskId int64) error {
	return nil
}
