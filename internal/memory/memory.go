package memory

import (
	"context"
	"time"

	memTypes "github.com/me-demon/chatai/v1/types/memory"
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
	Save(ctx context.Context, memory MemoryModel) error
	GetChatList(ctx context.Context, userID string) ([]MemoryModel, error)
	GetChatMessages(ctx context.Context, chatID string) ([]MemoryModel, error)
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
	repo    MemoryManagerRepo
	options Options
}

func NewMemoryManager(repo MemoryManagerRepo, config Config, opts ...Option) *MemoryManager {
	mm := &MemoryManager{
		repo: repo,
		options: Options{
			SaveToDB:  false,
			Anonymous: false,
		},
	}
	for _, opt := range opts {
		opt(&mm.options)
	}
	if !config.AllowSaveToDB {
		mm.options.SaveToDB = false
	}
	if !config.AllowAnonymous {
		mm.options.Anonymous = false
	}
	return mm
}
func (mm *MemoryManager) Save(ctx context.Context, mem MemoryModel) error {
	if !mm.options.SaveToDB {
		return nil
	}
	if !mm.options.Anonymous && mem.UserID == "" {
		return memTypes.ErrUserIDRequired
	}
	if mem.ChatID == "" {
		return memTypes.ErrChatIDRequired
	}
	if mem.ShortMsg == "" {
		return memTypes.ErrShortMsgRequired
	}
	if mem.ReqMessage == "" {
		return memTypes.ErrReqMessageRequired
	}
	if mem.AnsMessage == "" {
		return memTypes.ErrAnsMessageRequired
	}
	if mem.Date.IsZero() {
		mem.Date = time.Now()
	}
	return mm.repo.Save(ctx, mem)
}
func (mm *MemoryManager) GetChatList(ctx context.Context, userID string) ([]MemoryModel, error) {
	return mm.repo.GetChatList(ctx, userID)
}
func (mm *MemoryManager) GetChatMessages(ctx context.Context, chatID string) ([]MemoryModel, error) {
	return mm.repo.GetChatMessages(ctx, chatID)
}
