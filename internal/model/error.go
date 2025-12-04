/**
 * @author: Leon Cheung
 * @email: leon.loeng.cheung@gmail.com
 */
package model

import (
	"errors"

	"go.mongodb.org/mongo-driver/mongo"
)

var (
	ErrNotFound           = mongo.ErrNoDocuments
	ErrInvalidObjectId    = errors.New("invalid objectId")
	ErrNotUser            = errors.New("user not found")
	ErrDepartmentNotFound = errors.New("department not found")
)
