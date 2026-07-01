package memory

import (
	"context"
	"time"
)

type MemoryModel struct {
	Date          time.Time
	UserID        string
	ChatID        string
	ShortMsg      string
	ChatMessageID string
	ReqMessage    string
	AnsMessage    string
}

type MemoryManagerRepo interface {
	Save(ctx context.Context, memory *MemoryModel) error
	GetChatList(ctx context.Context, userID *string) ([]*MemoryModel, error)
	GetChatMessages(ctx context.Context, chatID *string) ([]*MemoryModel, error)
}

type Options struct {
	SaveToDB  bool
	Anonymous bool
}

type Config struct {
	AllowSaveToDB  bool
	AllowAnonymous bool
}

type Option func(*Options)

func WithSaveToDB(enable bool) Option {
	return func(o *Options) {
		o.SaveToDB = enable
	}
}

func WithAnonymous(enable bool) Option {
	return func(o *Options) {
		o.Anonymous = enable
	}
}

type MemoryManager struct {
	repo MemoryManagerRepo
}

func NewMemoryManager(repo MemoryManagerRepo, config Config, opts ...Option) *MemoryManager {
	if repo == nil {
		return nil
	}
	return &MemoryManager{
		repo: repo,
	}
}

func (mm *MemoryManager) Save(ctx context.Context, memory *MemoryModel) error {
	return mm.repo.Save(ctx, memory)
}

func (mm *MemoryManager) GetChatList(ctx context.Context, userID *string) ([]*MemoryModel, error) {
	return mm.repo.GetChatList(ctx, userID)
}

func (mm *MemoryManager) GetChatMessages(ctx context.Context, chatID *string) ([]*MemoryModel, error) {
	return mm.repo.GetChatMessages(ctx, chatID)
}
