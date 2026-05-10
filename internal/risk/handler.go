package risk

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vivek/adaptive-zero-trust-iam-engine/internal/audit"
)

func AccessDecisionHandler(c *gin.Context) {
	var request AccessRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	decision := EvaluateRisk(request)

	audit.Record(
		request.UserID,
		request.Resource,
		decision.Decision,
		decision.RiskScore,
		decision.Reasons,
	)

	c.JSON(http.StatusOK, decision)
}
