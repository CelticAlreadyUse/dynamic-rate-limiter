package response

import (
	"github.com/gin-gonic/gin"
)

func Error(ctx *gin.Context, status int, message string, err interface{}) {
	ctx.JSON(status, gin.H{
		"message": message,
		"error":   err,
	})
}

func Success(ctx *gin.Context, status int, data interface{}, pagination interface{}) {
	res := gin.H{
		"data": data,
	}
	if pagination != nil {
		res["pagination"] = pagination
	}
	ctx.JSON(status, res)
}
