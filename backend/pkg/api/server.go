package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shinvauh/fusion-observatory/backend/pkg/matching"
)

type Server struct {
	Router    *gin.Engine
	OrderBook *matching.OrderBook
}

func NewServer(ob *matching.OrderBook) *Server {
	r := gin.Default()
	s := &Server{
		Router:    r,
		OrderBook: ob,
	}
	s.routes()
	return s
}

func (s *Server) routes() {
	s.Router.POST("/orders", s.placeOrder)
	s.Router.GET("/orderbook", s.getOrderBook)
}

func (s *Server) Run(addr string) error {
	return s.Router.Run(addr)
}

// Handlers

type PlaceOrderRequest struct {
	Side   string  `json:"side" binding:"required"`
	Type   string  `json:"type" binding:"required"`
	Price  float64 `json:"price"`
	Amount float64 `json:"amount" binding:"required"`
}

func (s *Server) placeOrder(c *gin.Context) {
	var req PlaceOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate inputs
	var side matching.Side
	if req.Side == "buy" {
		side = matching.Buy
	} else if req.Side == "sell" {
		side = matching.Sell
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid side"})
		return
	}

	var oType matching.OrderType
	if req.Type == "limit" {
		oType = matching.Limit
	} else if req.Type == "market" {
		oType = matching.Market
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid type"})
		return
	}

	order := &matching.Order{
		ID:        uuid.New().String(),
		Side:      side,
		Type:      oType,
		Price:     req.Price,
		Amount:    req.Amount,
		Timestamp: 0, // In real app, use time.Now().UnixNano()
	}

	matches, err := s.OrderBook.PlaceOrder(order)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"order_id": order.ID,
		"matches":  matches,
	})
}

func (s *Server) getOrderBook(c *gin.Context) {
	// Simple snapshot return
	c.JSON(http.StatusOK, gin.H{
		"bids": s.OrderBook.Bids,
		"asks": s.OrderBook.Asks,
	})
}
