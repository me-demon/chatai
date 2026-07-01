package data

import (
	"context"

	"github.com/me-demon/chatai/internal/memory"
)

type dataMemory struct {
	data *data
}

// GetChatList implements memory.MemoryManagerRepo.
func (d *dataMemory) GetChatList(ctx context.Context, userID string) ([]memory.MemoryModel, error) {
	panic("unimplemented")
}

// GetChatMessages implements memory.MemoryManagerRepo.
func (d *dataMemory) GetChatMessages(ctx context.Context, chatID string) ([]memory.MemoryModel, error) {
	panic("unimplemented")
}

// Save implements memory.MemoryManagerRepo.
func (d *dataMemory) Save(ctx context.Context, memory memory.MemoryModel) error {
	panic("unimplemented")
}

var _ memory.MemoryManagerRepo = (*dataMemory)(nil)

func NewMemoryData(data *data) memory.MemoryManagerRepo {
	return &dataMemory{
		data: data,
	}
}
