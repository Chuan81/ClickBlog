package controllers

import (
	"errors"
	"github.com/Chuan81/ClickBlog/global"
	"github.com/Chuan81/ClickBlog/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CreateExchangeRate(ctx *gin.Context) {
	var exchangeRate models.ExchangeRate

	if err := ctx.ShouldBindBodyWithJSON(&exchangeRate); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "汇率请求失败"})
		return
	}

	exchangeRate.Date = time.Now()

	exchangeRate.ID = 0
	if err := global.Db.Create(&exchangeRate).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "汇率请求失败"})
		return
	}

	ctx.JSON(http.StatusOK, exchangeRate)
}

func GetExchangeRate(ctx *gin.Context) {
	var exchangeRates []models.ExchangeRate

	if err := global.Db.Find(&exchangeRates).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "汇率请求失败"})
		} else {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "汇率请求失败"})
		}
		return
	}
	ctx.JSON(http.StatusOK, exchangeRates)
}
