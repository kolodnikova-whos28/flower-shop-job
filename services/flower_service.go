package services

import (
	"errors"
	"math"

	"flower-shop/database"
	"flower-shop/dto"
	"flower-shop/models"
	"gorm.io/gorm"
)

func CreateFlower(userID uint, req dto.CreateFlowerRequest) (*models.Flower, error) {
	flower := models.Flower{
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
	}
	err := database.DB.Create(&flower).Error
	return &flower, err
}

func GetFlowerByID(flowerID, userID uint) (*models.Flower, error) {
	var flower models.Flower
	if err := database.DB.Where("id = ? AND user_id = ?", flowerID, userID).First(&flower).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("flower not found")
		}
		return nil, err
	}
	return &flower, nil
}

func GetAllFlowers(userID uint, page, limit int) (*dto.PaginatedFlowers, error) {
	var flowers []models.Flower
	var total int64
	offset := (page - 1) * limit

	query := database.DB.Model(&models.Flower{}).Where("user_id = ?", userID)
	query.Count(&total)
	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&flowers).Error; err != nil {
		return nil, err
	}

	data := make([]dto.FlowerResponse, len(flowers))
	for i, f := range flowers {
		data[i] = dto.FlowerResponse{
			ID:          f.ID,
			Name:        f.Name,
			Description: f.Description,
			Price:       f.Price,
			Stock:       f.Stock,
			CreatedAt:   f.CreatedAt.Format("2006-01-02T15:04:05Z"),
			UpdatedAt:   f.UpdatedAt.Format("2006-01-02T15:04:05Z"),
		}
	}
	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	return &dto.PaginatedFlowers{
		Data: data,
		Meta: dto.PaginationMeta{
			Total:      total,
			Page:       page,
			Limit:      limit,
			TotalPages: totalPages,
		},
	}, nil
}

func UpdateFlower(flowerID, userID uint, req dto.UpdateFlowerRequest) (*models.Flower, error) {
	flower, err := GetFlowerByID(flowerID, userID)
	if err != nil {
		return nil, err
	}
	updates := map[string]interface{}{}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.Price > 0 {
		updates["price"] = req.Price
	}
	if req.Stock >= 0 {
		updates["stock"] = req.Stock
	}
	if len(updates) > 0 {
		database.DB.Model(&flower).Updates(updates)
	}
	
	return GetFlowerByID(flowerID, userID)
}

func DeleteFlower(flowerID, userID uint) error {
	flower, err := GetFlowerByID(flowerID, userID)
	if err != nil {
		return err
	}
	return database.DB.Delete(&flower).Error
}