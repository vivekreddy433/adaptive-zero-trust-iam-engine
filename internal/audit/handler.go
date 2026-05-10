package audit

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetAuditLogs(c *gin.Context) {
	logs, err := GetLogs()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch audit logs",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"logs": logs,
	})
}
