package api

import (
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Server struct {
	router *gin.Engine
	coll   *mongo.Collection
}

func NewServer(coll *mongo.Collection) *Server {
	server := &Server{coll: coll}

	router := gin.Default()

	apiRoutes := router.Group("/api/v1/employee")

	apiRoutes.GET("/:id", server.getEmployee)
	apiRoutes.GET("/all", server.getAll)
	apiRoutes.POST("/create", server.createEmployee)
	apiRoutes.PUT("/update/:id", server.updateEmployee)
	apiRoutes.DELETE("/delete/:id", server.deleteEmployee)
	server.router = router
	return server
}

func (server *Server) Start(address string) error {
	return server.router.Run(address)
}
