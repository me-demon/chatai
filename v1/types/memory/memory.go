package memory

import (
	"errors"
)

var (
	ErrNotImplemented     = errors.New("[memory manager] not implemented,this is default implementation")
	ErrUserIDRequired     = errors.New("[memory manager] user ID is required")
	ErrChatIDRequired     = errors.New("[memory manager] chat ID is required")
	ErrShortMsgRequired   = errors.New("[memory manager] short message is required")
	ErrReqMessageRequired = errors.New("[memory manager] request message is required")
	ErrAnsMessageRequired = errors.New("[memory manager] answer message is required")
)
