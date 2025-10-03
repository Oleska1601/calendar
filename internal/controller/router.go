package controller

import (
	_ "calendar/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"

	ginSwagger "github.com/swaggo/gin-swagger"
)

func (s *Server) SetupRouter() {
	router := gin.Default()
	router.Use(loggingMiddleware())
	router.GET("/events_for_day", s.GetEventsForDayHandler)
	router.GET("/events_for_week", s.GetEventsForWeekHandler)
	router.GET("/events_for_month", s.GetEventsForMonthHandler)

	router.POST("/create_event", s.CreateEventHandler)
	router.PUT("/update_event", s.UpdateEventHandler)
	router.PUT("/delete_event/:event_id", s.DeleteEventHandler)

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	s.Server.Handler = router
}
