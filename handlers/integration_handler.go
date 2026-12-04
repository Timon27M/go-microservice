package handlers

import (
	"time"

	"go-microservice/services"
)

// writeAuditAsync — единая точка для записи audit-события в S3.
func writeAuditAsync(svc *services.IntegrationService, action string, userID int, name, email string) {
	if svc == nil {
		return
	}
	svc.WriteAuditAsync(services.AuditEntry{
		Timestamp: time.Now().UTC(),
		Action:    action,
		UserID:    userID,
		UserName:  name,
		UserEmail: email,
	})
}