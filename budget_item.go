package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type BudgetItem struct {
	gorm.Model
	Type        BudgetItemType  `json:"type"`
	Description string          `json:"description"`
	AmountCents uint64          `json:"amount_cents"`
	Start       *datatypes.Date `json:"start"`
	End         *datatypes.Date `json:"end"`
}

type CreateBudgetItemInput struct {
	Type        *BudgetItemType `binding:"required" json:"type"`
	Description string          `binding:"required" json:"description"`
	AmountCents *uint64         `binding:"required" json:"amount_cents"`
	Start       *string         `json:"start"`
	End         *string         `json:"end"`
}

type UpdateBudgetItemInput struct {
	Description *string `json:"description"`
	AmountCents *uint64 `json:"amount_cents"`
	Start       *string `json:"start"`
	End         *string `json:"end"`
}

func parseDate(s string) (*datatypes.Date, error) {
	if v, err := time.Parse(time.DateOnly, s); err != nil {
		return nil, err
	} else {
		d := datatypes.Date(v)
		return &d, nil
	}
}

func createBudgetItem(c *gin.Context) {
	var input CreateBudgetItemInput
	var err error
	if err = c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	var start, end *datatypes.Date

	if input.Start != nil {
		if start, err = parseDate(*input.Start); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "Could not parse start: " + err.Error(),
				"data":    nil,
			})
			return
		}
	}

	if input.End != nil {
		if end, err = parseDate(*input.End); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "Could not parse end: " + err.Error(),
				"data":    nil,
			})
			return
		}
	}

	budgetItem := BudgetItem{
		Type:        *input.Type,
		Description: input.Description,
		AmountCents: *input.AmountCents,
		Start:       start,
		End:         end,
	}

	if err := gorm.G[BudgetItem](db).Create(ctx, &budgetItem); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
			"data":    nil,
		})
	} else {
		c.JSON(http.StatusOK, gin.H{
			"message": "success",
			"data":    input,
		})
	}
}

func getBudgetItems(c *gin.Context) {
	query := gorm.G[BudgetItem](db).Where("1=1")

	if budgetItemTypeQuery := c.Query("type"); budgetItemTypeQuery != "" {
		if t, err := BudgetItemTypeFromString(budgetItemTypeQuery); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "Could not parse type query parameter: " + err.Error(),
				"data":    []interface{}{},
			})
			return
		} else {
			query = query.Where("type = ?", t)
		}
	}

	if startQuery := c.Query("start"); startQuery != "" {
		if t, err := time.Parse(time.DateOnly, startQuery); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "Could not parse start query parameter: " + err.Error(),
				"data":    []interface{}{},
			})
			return
		} else {
			query = query.Where("end >= ? OR end IS NULL", datatypes.Date(t))
		}
	}

	if endQuery := c.Query("end"); endQuery != "" {
		if t, err := time.Parse(time.DateOnly, endQuery); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "Could not parse end query parameter: " + err.Error(),
				"data":    []interface{}{},
			})
			return
		} else {
			query = query.Where("start <= ? OR start IS NULL", datatypes.Date(t))
		}
	}

	if budgetItems, err := query.Find(ctx); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
			"data":    []interface{}{},
		})
	} else {
		c.JSON(http.StatusOK, gin.H{
			"message": "success",
			"data":    budgetItems,
		})
	}
}

func getBudgetItem(c *gin.Context) {
	id := c.Param("id")

	if budgetItem, err := gorm.G[BudgetItem](db).Where("id = ?", id).First(ctx); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
			"data":    nil,
		})
	} else {
		c.JSON(http.StatusOK, gin.H{
			"message": "success",
			"data":    budgetItem,
		})
	}
}

func updateBudgetItem(c *gin.Context) {
	id := c.Param("id")

	var budgetItem BudgetItem
	var err error
	if budgetItem, err = gorm.G[BudgetItem](db).Where("id = ?", id).First(ctx); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	var input UpdateBudgetItemInput
	if err = c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	updateItem := make(map[string]interface{})

	if input.Description != nil {
		updateItem["Description"] = *input.Description
	}
	if input.AmountCents != nil {
		updateItem["AmountCents"] = *input.AmountCents
	}
	if input.Start != nil {
		if start, err := parseDate(*input.Start); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "Could not parse start: " + err.Error(),
				"data":    nil,
			})
			return
		} else {
			updateItem["Start"] = start
		}
	}
	if input.End != nil {
		if end, err := parseDate(*input.End); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "Could not parse end: " + err.Error(),
				"data":    nil,
			})
			return
		} else {
			updateItem["End"] = end
		}
	}

	if err = db.Model(&budgetItem).Updates(updateItem).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
			"data":    nil,
		})
	} else {
		c.JSON(http.StatusOK, gin.H{
			"message": "success",
			"data":    budgetItem,
		})
	}
}

func deleteBudgetItem(c *gin.Context) {
	id := c.Param("id")

	if _, err := gorm.G[BudgetItem](db).Where("id = ?", id).Delete(ctx); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
			"data":    nil,
		})
	} else {
		c.JSON(http.StatusOK, gin.H{
			"message": "success",
			"data":    nil,
		})
	}
}
