package data

import (
	"context"

	memoryTypes "github.com/me-demon/chatai/v1/types/memory"
)

type MemoryData struct {
}

// GetChatList implements memory.MemoryManagerRepo.
func (m *MemoryData) GetChatList(ctx context.Context, userID string) ([]memoryTypes.MemoryModel, error) {
	panic("unimplemented")
}

// GetChatMessages implements memory.MemoryManagerRepo.
func (m *MemoryData) GetChatMessages(ctx context.Context, chatID string) ([]memoryTypes.MemoryModel, error) {
	panic("unimplemented")
}

// Save implements memory.MemoryManagerRepo.
func (m *MemoryData) Save(ctx context.Context, memory memoryTypes.MemoryModel) error {
	panic("unimplemented")
}

func NewMemoryData(data *data) memoryTypes.MemoryManagerRepo {
	return &MemoryData{}
}
