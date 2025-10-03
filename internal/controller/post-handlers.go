package controller

import (
	"calendar/internal/entity"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// CreateEventHandler godoc
// @Summary Create a new event
// @Description Creates a new calendar event with the provided details
// @Tags events
// @Accept json
// @Produce json
// @Param user_id query int true "user ID" minimum(1)
// @Param event body entity.CreateEventRequest true "calendar event"
// @Success 200 {object} string "create event successful"
// @Failure 400 {object} string "invalid input"
// @Failure 503 {object} string "service is unavailable"
// @Router /create_event [post]
func (s *Server) CreateEventHandler(c *gin.Context) {
	userIDStr := c.Query("user_id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil || userID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
		return
	}
	var eventRequest entity.CreateEventRequest
	if err := c.ShouldBindJSON(&eventRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid event"})
		return
	}
	date, err := time.Parse("2006-01-02", eventRequest.Date)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid date format, use YYYY-MM-DD"})
		return
	}

	event := entity.Event{
		Date:      date,
		EventName: eventRequest.EventName,
	}
	eventID, err := s.usecase.CreateEvent(userID, event)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return

	}
	c.JSON(http.StatusOK, gin.H{
		"message":  "create event successful",
		"event_id": eventID,
	})

}

// UpdateEventHandler godoc
// @Summary Update event
// @Description Update event with new provided details
// @Tags events
// @Accept json
// @Produce json
// @Param user_id query int true "user ID" minimum(1)
// @Param event body entity.UpdateEventRequest true "calendar event"
// @Success 200 {object} string "update event successful"
// @Failure 400 {object} string "invalid input"
// @Failure 503 {object} string "service is unavailable"
// @Router /update_event [put]
func (s *Server) UpdateEventHandler(c *gin.Context) {
	userIDStr := c.Query("user_id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil || userID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
		return
	}
	var eventRequest entity.UpdateEventRequest
	if err := c.ShouldBindJSON(&eventRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid event"})
		return
	}
	date, err := time.Parse("2006-01-02", eventRequest.Date)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid date format, use YYYY-MM-DD"})
		return
	}

	event := entity.Event{
		EventID:   eventRequest.EventID,
		Date:      date,
		EventName: eventRequest.EventName,
	}
	err = s.usecase.UpdateEvent(userID, event)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return

	}
	c.JSON(http.StatusOK, gin.H{
		"message": "update event successful",
	})

}

// DeleteEventHandler godoc
// @Summary Delete event
// @Description Delete event with new provided details
// @Tags events
// @Accept json
// @Produce json
// @Param user_id query int true "user ID" minimum(1)
// @Param event_id path int true "event ID"
// @Success 200 {object} string "delete event successful"
// @Failure 400 {object} string "invalid input"
// @Failure 503 {object} string "service is unavailable"
// @Router /delete_event/{event_id} [put]
func (s *Server) DeleteEventHandler(c *gin.Context) {
	userIDStr := c.Query("user_id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil || userID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
		return
	}
	eventIDStr := c.Param("event_id")
	eventID, err := strconv.ParseInt(eventIDStr, 10, 64)
	if err != nil || eventID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid event_id"})
		return
	}
	err = s.usecase.DeleteEvent(userID, eventID)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return

	}
	c.String(http.StatusOK, "delete event successful")

}
