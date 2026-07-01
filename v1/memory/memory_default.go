package memory

import (
	"context"

	"github.com/me-demon/chatai/internal/data"
	"github.com/me-demon/chatai/internal/memory"
	dataTypes "github.com/me-demon/chatai/v1/types/data"
	memTypes "github.com/me-demon/chatai/v1/types/memory"
)

type MemoryManagerRepoImplInner struct {
	memoryManager *memory.MemoryManager
}

// TODO
func NewMemoryManagerRepoInner(cfg *dataTypes.DbConfig) *MemoryManagerRepoImplInner {
	d := data.NewData(cfg)
	mem := data.NewMemoryData(d)
	memoryManager := memory.NewMemoryManager(mem, memory.Config{})
	return &MemoryManagerRepoImplInner{
		memoryManager: memoryManager,
	}
}
func (m *MemoryManagerRepoImplInner) Save(ctx context.Context, memory *MemoryModel) error {
	return memTypes.ErrNotImplemented
}
func (m *MemoryManagerRepoImplInner) GetChatList(ctx context.Context, userID *string) ([]*MemoryModel, error) {
	return nil, memTypes.ErrNotImplemented
}

func (m *MemoryManagerRepoImplInner) GetChatMessages(ctx context.Context, chatID *string) ([]*MemoryModel, error) {
	return nil, memTypes.ErrNotImplemented
}
