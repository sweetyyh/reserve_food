package handler

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"yierbubu_project/store"
)

var pickupNames = map[string]struct{}{
	"布布": {},
	"一二": {},
}

type OrderItem struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
}

type CreateOrderRequest struct {
	OrderType   string      `json:"orderType"`
	TableNumber string      `json:"tableNumber"`
	OrderNote   string      `json:"orderNote"`
	Items       []OrderItem `json:"items"`
}

func CreateOrder(c *gin.Context) {
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "请求参数格式不正确。"})
		return
	}

	req.OrderType = strings.TrimSpace(req.OrderType)
	req.TableNumber = strings.TrimSpace(req.TableNumber)
	req.OrderNote = strings.TrimSpace(req.OrderNote)

	if len(req.Items) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "提交失败：购物车为空。"})
		return
	}

	items := make([]store.OrderItem, 0, len(req.Items))
	for _, item := range req.Items {
		if strings.TrimSpace(item.ID) == "" || strings.TrimSpace(item.Name) == "" || item.Quantity <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"message": "订单菜品数据不完整。"})
			return
		}
		items = append(items, store.OrderItem{
			ID:       strings.TrimSpace(item.ID),
			Name:     strings.TrimSpace(item.Name),
			Quantity: item.Quantity,
		})
	}

	switch req.OrderType {
	case "pickup":
		if _, ok := pickupNames[req.TableNumber]; !ok {
			c.JSON(http.StatusBadRequest, gin.H{"message": "自提取餐人仅支持布布或一二。"})
			return
		}
	case "delivery":
		if req.TableNumber == "" {
			c.JSON(http.StatusBadRequest, gin.H{"message": "外卖请填写收货信息。"})
			return
		}
	default:
		c.JSON(http.StatusBadRequest, gin.H{"message": "配送方式无效。"})
		return
	}

	orderNumber := fmt.Sprintf("SN%d", time.Now().UnixMilli()%1000000)
	if err := store.CreateOrder(c.Request.Context(), store.Order{
		OrderNumber: orderNumber,
		OrderType:   req.OrderType,
		ContactInfo: req.TableNumber,
		OrderNote:   req.OrderNote,
		Items:       items,
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "订单保存失败，请稍后重试。"})
		return
	}

	fulfillmentLabel := "取餐人"
	fulfillmentSummary := "自提"
	if req.OrderType == "delivery" {
		fulfillmentLabel = "收货信息"
		fulfillmentSummary = "外卖"
	}

	c.JSON(http.StatusOK, gin.H{
		"orderNumber": orderNumber,
		"message": fmt.Sprintf(
			"订单已提交。订单号 %s，配送方式：%s，%s：%s，共 %d 种菜品。",
			orderNumber,
			fulfillmentSummary,
			fulfillmentLabel,
			req.TableNumber,
			len(req.Items),
		),
	})
}
