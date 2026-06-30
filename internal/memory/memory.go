package memory

import (
	"context"
	"errors"
	"time"

	memTypes "github.com/me-demon/chatai/v1/types/memory"
)

var (
	ErrNotImplemented     = errors.New("[memory manager] not implemented,this is default implementation")
	ErrUserIDRequired     = errors.New("[memory manager] user ID is required")
	ErrChatIDRequired     = errors.New("[memory manager] chat ID is required")
	ErrShortMsgRequired   = errors.New("[memory manager] short message is required")
	ErrReqMessageRequired = errors.New("[memory manager] request message is required")
	ErrAnsMessageRequired = errors.New("[memory manager] answer message is required")
)

type MemoryManagerRepo interface {
	Save(ctx context.Context, memory MemoryModel) error
	GetChatList(ctx context.Context, userID string) ([]MemoryModel, error)
	GetChatMessages(ctx context.Context, chatID string) ([]MemoryModel, error)
}

type MemoryManagerRepoImpl struct {
}

func NewMemoryManagerRepoDefault() *MemoryManagerRepoImpl {
	return &MemoryManagerRepoImpl{}
}
func (m *MemoryManagerRepoImpl) Save(ctx context.Context, memory MemoryModel) error {
	return ErrNotImplemented
}
func (m *MemoryManagerRepoImpl) GetChatList(ctx context.Context, userID string) ([]MemoryModel, error) {
	return nil, ErrNotImplemented
}

func (m *MemoryManagerRepoImpl) GetChatMessages(ctx context.Context, chatID string) ([]MemoryModel, error) {
	return nil, ErrNotImplemented
}

type MemoryModel = memTypes.MemoryModel
type Options = memTypes.Options
type Config = memTypes.Config
type Option = memTypes.Option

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
	options memTypes.Options
	repo    memTypes.MemoryManagerRepo
}

func NewMemoryManager(repo memTypes.MemoryManagerRepo, config Config, opts ...Option) *MemoryManager {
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
func (mm *MemoryManager) Save(ctx context.Context, memory MemoryModel) error {
	if !mm.options.SaveToDB {
		return nil
	}
	if !mm.options.Anonymous && memory.UserID == "" {
		return ErrUserIDRequired
	}
	if memory.ChatID == "" {
		return ErrChatIDRequired
	}
	if memory.ShortMsg == "" {
		return ErrShortMsgRequired
	}
	if memory.ReqMessage == "" {
		return ErrReqMessageRequired
	}
	if memory.AnsMessage == "" {
		return ErrAnsMessageRequired
	}
	if memory.Date.IsZero() {
		memory.Date = time.Now()
	}
	return mm.repo.Save(ctx, memTypes.MemoryModel(memory))
}
func (mm *MemoryManager) GetChatList(ctx context.Context, userID string) ([]MemoryModel, error) {
	return mm.repo.GetChatList(ctx, userID)
}
func (mm *MemoryManager) GetChatMessages(ctx context.Context, chatID string) ([]MemoryModel, error) {
	return mm.repo.GetChatMessages(ctx, chatID)
}
