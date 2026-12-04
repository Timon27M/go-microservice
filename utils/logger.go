package utils

import (
	// "fmt"
	"log"
	"sync"
	"time"
)

type AuditEntry struct {
	Timestamp time.Time `json:"timestamp"`
	Action    string    `json:"action"`      // CREATE / UPDATE / DELETE
	UserID    int       `json:"user_id"`
}

func LogUserAction(action string, userID int) {
	go func() {
		entry := AuditEntry{
			Timestamp: time.Now().UTC(),
			Action:    action,
			UserID:    userID,
		}

		log.Printf("[AUDIT] action=%s user_id=%d ts=%s",
			entry.Action, entry.UserID, entry.Timestamp.Format(time.RFC3339))
	}()
}

// SendNotification — асинхронно «отправляет уведомление».
func SendNotification(event string, userID int) {
	go func() {
		// Имитация сетевой задержки — чтобы было видно, что горутина реально асинхронна
		time.Sleep(50 * time.Millisecond)
		log.Printf("[NOTIFY] event=%s user_id=%d", event, userID)
	}()
}

// HandleErrorAsync — асинхронная обработка ошибки.
func HandleErrorAsync(context string, err error) {
	go func() {
		log.Printf("[ERROR] context=%s err=%v", context, err)
	}()
}

var _ = sync.Mutex{} // заглушка, чтобы sync не был неиспользуемым импортом