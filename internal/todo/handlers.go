package todo

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// Handler holds the service dependency
type Handler struct {
	service Service
}

// NewHandler creates a new handler instance
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// getErrorStatus determines the appropriate HTTP status code for an error
func getErrorStatus(err error) int {
	errMsg := err.Error()
	if strings.Contains(errMsg, "validation error") ||
		strings.Contains(errMsg, "already exists") ||
		strings.Contains(errMsg, "cannot") {
		return http.StatusBadRequest
	}
	if strings.Contains(errMsg, "not found") {
		return http.StatusNotFound
	}
	return http.StatusInternalServerError
}

// CreateTodo handles POST /todos
func (h *Handler) CreateTodo(c *gin.Context) {
	var req TodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	todo, err := h.service.CreateTodo(req)
	if err != nil {
		status := getErrorStatus(err)
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, todo)
}

// GetTodos handles GET /todos
func (h *Handler) GetTodos(c *gin.Context) {
	// Parse query parameters
	var completed *bool
	if compStr := c.Query("completed"); compStr != "" {
		if comp, err := strconv.ParseBool(compStr); err == nil {
			completed = &comp
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid 'completed' parameter"})
			return
		}
	}

	limit := 10 // default
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	offset := 0
	if offsetStr := c.Query("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	todos, err := h.service.GetFilteredTodos(completed, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve todos"})
		return
	}

	c.JSON(http.StatusOK, todos)
}

// GetTodo handles GET /todos/:id
func (h *Handler) GetTodo(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	todo, err := h.service.GetTodoByID(uint(id))
	if err != nil {
		status := getErrorStatus(err)
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, todo)
}

// UpdateTodo handles PUT /todos/:id
func (h *Handler) UpdateTodo(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var req TodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	todo, err := h.service.UpdateTodo(uint(id), req)
	if err != nil {
		status := getErrorStatus(err)
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, todo)
}

// DeleteTodo handles DELETE /todos/:id
func (h *Handler) DeleteTodo(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	err = h.service.DeleteTodo(uint(id))
	if err != nil {
		status := getErrorStatus(err)
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Todo deleted"})
}