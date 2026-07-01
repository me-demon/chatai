package d

import (
	"context"

	v1 "github.com/me-demon/chatai/v1"
)

type d struct {
}

// Chat implements v1.ChatRepo.
func (d *d) Chat(ctx context.Context, messages []v1.MessageContext, ch chan string) error {
	panic("unimplemented")
}

func NewD() v1.ChatRepo {
	return &d{}
}
