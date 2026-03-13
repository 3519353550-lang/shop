package pkg

import (
	"fmt"
	"github.com/google/uuid"
	"time"
)

func OrderSn() string {
	ti := time.Now().String()
	news := uuid.NewString()
	return fmt.Sprintf("OS-%v-%v", ti[:20], news[:8])
}
