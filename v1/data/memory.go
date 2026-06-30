package data

import (
	"context"

	dataV1 "github.com/me-demon/chatai/internal/data"
	memTypes "github.com/me-demon/chatai/v1/types/memory"
)

type dataMemory struct {
	repo memTypes.MemoryManagerRepo
}

var _ memTypes.MemoryManagerRepo = (*dataMemory)(nil)

// GetChatList implements [memory.MemoryManagerRepo].
func (d *dataMemory) GetChatList(ctx context.Context, userID string) ([]memTypes.MemoryModel, error) {
	return d.repo.GetChatList(ctx, userID)
}

// GetChatMessages implements [memory.MemoryManagerRepo].
func (d *dataMemory) GetChatMessages(ctx context.Context, chatID string) ([]memTypes.MemoryModel, error) {
	panic("unimplemented")
}

// Save implements [memory.MemoryManagerRepo].
func (d *dataMemory) Save(ctx context.Context, memory memTypes.MemoryModel) error {
	panic("unimplemented")
}

func NewMemoryData() memTypes.MemoryManagerRepo {
	repo := dataV1.NewMemoryData(dataData)
	return &dataMemory{
		repo: repo,
	}
}
