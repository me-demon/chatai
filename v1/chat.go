package v1

import (
	"context"

	"github.com/me-demon/chatai/v1/memory"
)

type MessageContext struct {
	Role    string
	Content string
}
type ChatRepo interface {
	Chat(ctx context.Context, messages []MessageContext, ch chan string) error
}

type chat struct {
	repo   ChatRepo
	memory *memory.MemoryManager
}
type Option func(*chat)

func WithMemory(memory *memory.MemoryManager) Option {
	return func(c *chat) {
		c.memory = memory
	}
}
func NewChat(repo ChatRepo, opts ...Option) *chat {
	c := &chat{repo: repo}
	for _, opt := range opts {
		opt(c)
	}
	return c
}
func (c *chat) Chat(ctx context.Context, messages []MessageContext, ch chan string) error {
	return c.repo.Chat(ctx, messages, ch)
}
func (c *chat) IsMemoryEnabled() bool {
	return c.memory != nil
}
