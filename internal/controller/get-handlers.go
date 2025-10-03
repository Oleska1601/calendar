package controller

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// GetEventsForDayHandler godoc
// @Summary Get events for a specific day
// @Description Returns a list of events for the specified day
// @Tags events
// @Accept json
// @Produce json
// @Param user_id query int true "user ID" minimum(1)
// @Param date query string true "date in YYYY-MM-DD format" example("2023-12-20")
// @Success 200 {array} entity.Event "calendar events"
// @Failure 400 {object} string "invalid input"
// @Router /events_for_day [get]
func (s *Server) GetEventsForDayHandler(c *gin.Context) {
	userIDStr := c.Query("user_id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil || userID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
		return
	}
	dateStr := c.Query("date")
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date"})
		return
	}

	events := s.usecase.GetEventsForDay(userID, date)
	c.JSON(http.StatusOK, events)

}

// GetEventsForWeekHandler godoc
// @Summary Get events for a specific week
// @Description Returns a list of events for the specified week
// @Tags events
// @Accept json
// @Produce json
// @Param user_id query int true "user ID" minimum(1)
// @Param date query string true "date in YYYY-MM-DD format" example("2023-12-20")
// @Success 200 {array} entity.Event "calendar events"
// @Failure 400 {object} string "invalid input"
// @Router /events_for_week [get]
func (s *Server) GetEventsForWeekHandler(c *gin.Context) {
	userIDStr := c.Query("user_id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil || userID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
		return
	}
	dateStr := c.Query("date")
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date"})
		return
	}

	events := s.usecase.GetEventsForWeek(userID, date)
	c.JSON(http.StatusOK, events)

}

// GetEventsForMonthHandler godoc
// @Summary Get events for a specific month
// @Description Returns a list of events for the specified month
// @Tags events
// @Accept json
// @Produce json
// @Param user_id query int true "user ID" minimum(1)
// @Param date query string true "date in YYYY-MM-DD format" example("2023-12-20")
// @Success 200 {array} entity.Event "calendar events"
// @Failure 400 {object} string "invalid input"
// @Router /events_for_month [get]
func (s *Server) GetEventsForMonthHandler(c *gin.Context) {

	userIDStr := c.Query("user_id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil || userID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
		return
	}
	dateStr := c.Query("date")
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date"})
		return
	}

	events := s.usecase.GetEventsForMonth(userID, date)
	c.JSON(http.StatusOK, events)
}
