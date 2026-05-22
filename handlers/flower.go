package handlers

import (
	"net/http"
	"strconv"

	"flower-shop/database"
	"flower-shop/dto"
	"flower-shop/models"
	"flower-shop/services"
	"github.com/gin-gonic/gin"
)

// @Summary Список цветов
// @Description Возвращает пагинированный список цветов текущего пользователя
// @Tags Flowers
// @Security CookieAuth
// @Produce json
// @Param page query int false "Номер страницы" default(1)
// @Param limit query int false "Записей на странице" default(10)
// @Success 200 {object} dto.PaginatedFlowers
// @Failure 401 {object} map[string]string
// @Router /flowers [get]
func GetFlowers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	userID := c.GetUint("userID")
	result, err := services.GetAllFlowers(userID, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

// @Summary Цветок по ID
// @Tags Flowers
// @Security CookieAuth
// @Produce json
// @Param id path int true "ID цветка"
// @Success 200 {object} dto.FlowerResponse
// @Failure 404 {object} map[string]string
// @Router /flowers/{id} [get]
func GetFlower(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	userID := c.GetUint("userID")
	flower, err := services.GetFlowerByID(uint(id), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, flowerToResponse(*flower))
}

// @Summary Создать цветок
// @Tags Flowers
// @Security CookieAuth
// @Accept json
// @Produce json
// @Param request body dto.CreateFlowerRequest true "Данные цветка"
// @Success 201 {object} dto.FlowerResponse
// @Router /flowers [post]
func CreateFlower(c *gin.Context) {
	var req dto.CreateFlowerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userID := c.GetUint("userID")
	flower, err := services.CreateFlower(userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, flowerToResponse(*flower))
}

// @Summary Полное обновление цветка
// @Tags Flowers
// @Security CookieAuth
// @Accept json
// @Produce json
// @Param id path int true "ID"
// @Param request body dto.CreateFlowerRequest true "Новые данные"
// @Success 200 {object} dto.FlowerResponse
// @Router /flowers/{id} [put]
func UpdateFlowerPut(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req dto.CreateFlowerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userID := c.GetUint("userID")
	flower, err := services.GetFlowerByID(uint(id), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	flower.Name = req.Name
	flower.Description = req.Description
	flower.Price = req.Price
	flower.Stock = req.Stock
	database.DB.Save(&flower)
	c.JSON(http.StatusOK, flowerToResponse(*flower))
}

// @Summary Частичное обновление цветка
// @Tags Flowers
// @Security CookieAuth
// @Accept json
// @Produce json
// @Param id path int true "ID"
// @Param request body dto.UpdateFlowerRequest true "Поля для обновления"
// @Success 200 {object} dto.FlowerResponse
// @Router /flowers/{id} [patch]
func UpdateFlowerPatch(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req dto.UpdateFlowerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userID := c.GetUint("userID")
	flower, err := services.UpdateFlower(uint(id), userID, req)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, flowerToResponse(*flower))
}

// @Summary Удалить цветок (soft delete)
// @Tags Flowers
// @Security CookieAuth
// @Param id path int true "ID"
// @Success 204
// @Router /flowers/{id} [delete]
func DeleteFlower(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	userID := c.GetUint("userID")
	if err := services.DeleteFlower(uint(id), userID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func flowerToResponse(f models.Flower) dto.FlowerResponse {
	return dto.FlowerResponse{
		ID:          f.ID,
		Name:        f.Name,
		Description: f.Description,
		Price:       f.Price,
		Stock:       f.Stock,
		CreatedAt:   f.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:   f.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
}