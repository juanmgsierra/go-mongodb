package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type IdEmployee struct {
	ID string `uri:"id" binding:"required"`
}

func (server *Server) getEmployee(ctx *gin.Context) {
	var reqId IdEmployee
	if err := ctx.ShouldBindUri(&reqId); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"err": "err in param"})
		return
	}

	var result bson.M
	id, _ := bson.ObjectIDFromHex(reqId.ID)

	filter := bson.M{"_id": id}
	err := server.coll.FindOne(ctx, filter).Decode(&result)
	if err == mongo.ErrNoDocuments {
		ctx.JSON(http.StatusNotFound, gin.H{"err": "employee not found"})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (server *Server) getAll(ctx *gin.Context) {
	cursor, err := server.coll.Find(ctx, bson.M{})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer cursor.Close(ctx)

	var employees []bson.M
	if err = cursor.All(ctx, &employees); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, employees)
}

type Employee struct {
	ID           bson.ObjectID `bson:"_id,omitempty" json:"id"`
	DepartmentID int64         `bson:"departmentId" json:"departmentId"`
	Name         string        `bson:"name" json:"name"`
	Age          int           `bson:"age" json:"age"`
	Position     string        `bson:"position" json:"position"`
}

func (server *Server) createEmployee(ctx *gin.Context) {
	var emp Employee
	if err := ctx.ShouldBindJSON(&emp); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"err": "invalid request body"})
		return
	}

	emp.ID = bson.NilObjectID

	res, err := server.coll.InsertOne(ctx, emp)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"err": err.Error()})
		return
	}

	insertedID := fmt.Sprintf("%v", res.InsertedID)
	ctx.JSON(http.StatusOK, gin.H{
		"message": "employee created",
		"id":      insertedID,
	})
}

func (server *Server) updateEmployee(ctx *gin.Context) {
	var emp Employee
	if err := ctx.ShouldBindJSON(&emp); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"err": "invalid request body"})
		return
	}

	var reqId IdEmployee
	if err := ctx.ShouldBindUri(&reqId); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"err": "err in param"})
		return
	}

	var result bson.M
	id, _ := bson.ObjectIDFromHex(reqId.ID)

	filter := bson.M{"_id": id}
	err := server.coll.FindOne(ctx, filter).Decode(&result)
	if err == mongo.ErrNoDocuments {
		ctx.JSON(http.StatusNotFound, gin.H{"err": "employee not found"})
		return
	}

	update := bson.M{
		"$set": bson.M{
			"departmentId": emp.DepartmentID,
			"name":         emp.Name,
			"age":          emp.Age,
			"position":     emp.Position,
		},
	}

	_, err = server.coll.UpdateOne(ctx, filter, update)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"err": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "employee updated",
	})
}

func (server *Server) deleteEmployee(ctx *gin.Context) {
	var reqId IdEmployee
	if err := ctx.ShouldBindUri(&reqId); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"err": "err in param"})
		return
	}

	id, _ := bson.ObjectIDFromHex(reqId.ID)

	filter := bson.M{"_id": id}

	_, err := server.coll.DeleteOne(ctx, filter)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"err": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "employee removed",
	})
}
