package main

import (
	"log"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
)

type Item struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

var (
	items  []Item
	nextID = 1
	mu     sync.Mutex
)

func main() {
	r := gin.Default()

	// CORS
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// Initialize with sample data
	items = []Item{
		{ID: 1, Text: "Welcome to your app!"},
		{ID: 2, Text: "This is a full-stack application"},
	}
	nextID = 3

	// Routes
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	r.GET("/api/items", func(c *gin.Context) {
		mu.Lock()
		defer mu.Unlock()
		c.JSON(http.StatusOK, items)
	})

	r.POST("/api/items", func(c *gin.Context) {
		var item Item
		if err := c.BindJSON(&item); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		mu.Lock()
		item.ID = nextID
		nextID++
		items = append(items, item)
		mu.Unlock()

		c.JSON(http.StatusCreated, item)
	})

	r.DELETE("/api/items/:id", func(c *gin.Context) {
		id := c.Param("id")

		mu.Lock()
		defer mu.Unlock()

		for i, item := range items {
			if item.ID == atoi(id) {
				items = append(items[:i], items[i+1:]...)
				c.JSON(http.StatusOK, gin.H{"message": "deleted"})
				return
			}
		}

		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
	})

	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		n = n*10 + int(c-'0')
	}
	return n
}