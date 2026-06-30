package memory

import (
	"context"

	"github.com/me-demon/chatai/internal/memory"
	memTypes "github.com/me-demon/chatai/v1/types/memory"
)

type MemoryManagerRepoImpl struct {
}

var _ memTypes.MemoryManagerRepo = (*MemoryManagerRepoImpl)(nil)

func NewMemoryManagerRepoDefault() *MemoryManagerRepoImpl {
	return &MemoryManagerRepoImpl{}
}

func (m *MemoryManagerRepoImpl) Save(ctx context.Context, memory memTypes.MemoryModel) error {
	return memTypes.ErrNotImplemented
}

func (m *MemoryManagerRepoImpl) GetChatList(ctx context.Context, userID string) ([]memTypes.MemoryModel, error) {
	return nil, memTypes.ErrNotImplemented
}

func (m *MemoryManagerRepoImpl) GetChatMessages(ctx context.Context, chatID string) ([]memTypes.MemoryModel, error) {
	return nil, memTypes.ErrNotImplemented
}

type MemoryManager struct {
	manage *memory.MemoryManager
}

type Config = memTypes.Config
type Option = memTypes.Option
type MemoryManagerRepo = memTypes.MemoryManagerRepo

func NewMemoryManager(repo MemoryManagerRepo, config Config, opts ...Option) *MemoryManager {
	mm := &MemoryManager{
		manage: memory.NewMemoryManager(repo, config, opts...),
	}
	return mm
}

func (mm *MemoryManager) Save(ctx context.Context, memory memTypes.MemoryModel) error {
	return mm.manage.Save(ctx, memory)
}

func (mm *MemoryManager) GetChatList(ctx context.Context, userID string) ([]memTypes.MemoryModel, error) {
	return mm.manage.GetChatList(ctx, userID)
}

func (mm *MemoryManager) GetChatMessages(ctx context.Context, chatID string) ([]memTypes.MemoryModel, error) {
	return mm.manage.GetChatMessages(ctx, chatID)
}
