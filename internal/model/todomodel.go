/**
 * @author: Leon Cheung
 * @email: leon.loeng.cheung@gmail.com
 */
package model

import (
	"go.mongodb.org/mongo-driver/mongo"
)

type TodoModel interface {
	// 暂时留空，后续实现
}

type defaultTodoModel struct {
	col *mongo.Collection
}

func NewTodoModel(db *mongo.Database) TodoModel {
	return &defaultTodoModel{col: db.Collection("todo")}
}
