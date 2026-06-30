package memory

import (
	"context"
	"errors"
	"time"
)

var (
	ErrNotImplemented     = errors.New("[memory manager] not implemented,this is default implementation")
	ErrUserIDRequired     = errors.New("[memory manager] user ID is required")
	ErrChatIDRequired     = errors.New("[memory manager] chat ID is required")
	ErrShortMsgRequired   = errors.New("[memory manager] short message is required")
	ErrReqMessageRequired = errors.New("[memory manager] request message is required")
	ErrAnsMessageRequired = errors.New("[memory manager] answer message is required")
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
