package v1

import (
	"context"
	"fmt"
	"testing"

	v1 "github.com/me-demon/chatai/v1"
	"github.com/me-demon/chatai/v1/d"
	"github.com/me-demon/chatai/v1/memory"
	dataTypes "github.com/me-demon/chatai/v1/types/data"
)

type testImpl struct {
}

// GetChatList implements memory.MemoryManagerRepo.
func (t *testImpl) GetChatList(ctx context.Context, userID *string) ([]*memory.MemoryModel, error) {
	panic("unimplemented")
}

// GetChatMessages implements memory.MemoryManagerRepo.
func (t *testImpl) GetChatMessages(ctx context.Context, chatID *string) ([]*memory.MemoryModel, error) {
	panic("unimplemented")
}

// Save implements memory.MemoryManagerRepo.
func (t *testImpl) Save(ctx context.Context, memory *memory.MemoryModel) error {
	panic("unimplemented")
}

func newTestImpl() memory.MemoryManagerRepo {
	return &testImpl{}
}
func TestNewChat(t *testing.T) {
	chat1 := v1.NewChat(nil)
	chat2 := v1.NewChat(d.NewD())
	mm := memory.NewMemoryManager(nil, memory.Config{})
	chat3 := v1.NewChat(d.NewD(), v1.WithMemory(mm))
	chat4 := v1.NewChat(d.NewD(),
		v1.WithMemory(
			memory.NewMemoryManager(
				memory.NewMemoryManagerRepoInner(&dataTypes.DbConfig{}),
				memory.Config{},
			),
		),
	)

	chat5 := v1.NewChat(d.NewD(),
		v1.WithMemory(
			memory.NewMemoryManager(newTestImpl(), memory.Config{}),
		),
	)
	if chat1.IsMemoryEnabled() {
		t.Errorf("chat1 should have memory disable,but is able")
	}
	if chat2.IsMemoryEnabled() {
		t.Errorf("chat2 should have memory disable,but is able")
	}
	if chat3.IsMemoryEnabled() {
		t.Errorf("chat3 should have memory disable,but is able")
	}
	if !chat4.IsMemoryEnabled() {
		t.Errorf("chat4 should have memory enabled,but disbale")
	}
	if !chat5.IsMemoryEnabled() {
		t.Errorf("chat5 should have memory enabled,but disbale")
	}
	fmt.Println(chat1.IsMemoryEnabled())
	fmt.Println(chat2.IsMemoryEnabled())
	fmt.Println(chat3.IsMemoryEnabled())
	fmt.Println(chat4.IsMemoryEnabled())
	fmt.Println(chat5.IsMemoryEnabled())
	// tests := []struct {
	// 	name string
	// }{
	// 	// TODO: Add test cases.
	// }
	// for _, tt := range tests {
	// 	t.Run(tt.name, func(t *testing.T) {
	// 		if got := NewChat(tt.args.repo, tt.args.opts...); !reflect.DeepEqual(got, tt.want) {
	// 			t.Errorf("NewChat() = %v, want %v", got, tt.want)
	// 		}
	// 	})
	// }
}
