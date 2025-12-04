/**
 * @author: Leon Cheung
 * @email: leon.loeng.cheung@gmail.com
 */
package model

import (
	"SoulOffice/pkg/xerr"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// UserModel 用户数据访问接口，定义了用户相关的所有数据库操作方法
type UserModel interface {
	Insert(ctx context.Context, data *User) error               // 插入新用户记录
	FindOne(ctx context.Context, id string) (*User, error)      // 根据用户ID查找单个用户
	Update(ctx context.Context, data *User) error               // 更新用户信息
	Delete(ctx context.Context, id string) error                // 根据用户ID删除用户
	FindByName(ctx context.Context, name string) (*User, error) // 根据用户名查找用户
	FindAdminUser(ctx context.Context) (*User, error)           // 查找管理员用户
}

// defaultUserModel 用户数据访问的默认实现
type defaultUserModel struct {
	col *mongo.Collection // MongoDB集合引用
}

// NewUserModel 创建用户数据访问模型实例
func NewUserModel(db *mongo.Database) UserModel {
	col := db.Collection("user") // 获取user集合
	return &defaultUserModel{
		col: col,
	}
}

// Insert 插入新用户记录到数据库，如果用户ID为空会自动生成新的ObjectID和时间戳
func (m *defaultUserModel) Insert(ctx context.Context, data *User) error {
	if data.ID.IsZero() { // 如果ID为空，自动生成新的ObjectID和时间戳
		data.ID = primitive.NewObjectID()
		data.CreateAt = time.Now().Unix()
		data.UpdateAt = time.Now().Unix()
	}

	_, err := m.col.InsertOne(ctx, data)
	return err
}

// FindOne 根据用户ID查找单个用户
func (m *defaultUserModel) FindOne(ctx context.Context, id string) (*User, error) {
	oid, err := primitive.ObjectIDFromHex(id) // 将十六进制字符串转换为ObjectID
	if err != nil {
		return nil, xerr.WithMessagef(ErrInvalidObjectId, "id: %v", id)
	}

	var data User
	err = m.col.FindOne(ctx, bson.M{"_id": oid}).Decode(&data)
	switch err {
	case nil:
		return &data, nil
	case mongo.ErrNoDocuments:
		return nil, ErrNotUser // 用户不存在
	default:
		return nil, err
	}
}

// FindByName 根据用户名查找用户
func (m *defaultUserModel) FindByName(ctx context.Context, name string) (*User, error) {
	var user User
	err := m.col.FindOne(ctx, bson.M{"name": name}).Decode(&user)
	switch err {
	case nil:
		return &user, nil
	case mongo.ErrNoDocuments:
		return nil, xerr.WithMessagef(ErrNotUser, "err %v ; name %v", ErrNotUser.Error(), name)
	default:
		return nil, err
	}
}

// FindAdminUser 查找管理员用户，查找isAdmin字段为true的用户
func (m *defaultUserModel) FindAdminUser(ctx context.Context) (*User, error) {
	var data User
	err := m.col.FindOne(ctx, bson.M{"isAdmin": true}).Decode(&data)
	switch err {
	case nil:
		return &data, nil
	case mongo.ErrNoDocuments:
		return nil, ErrNotUser // 管理员用户不存在
	default:
		return nil, err
	}
}

// Update 更新用户信息
func (m *defaultUserModel) Update(ctx context.Context, data *User) error {
	data.UpdateAt = time.Now().Unix()
	_, err := m.col.UpdateOne(ctx, bson.M{"_id": data.ID}, bson.M{"$set": data})
	return err
}

// Delete 根据用户ID删除用户
func (m *defaultUserModel) Delete(ctx context.Context, id string) error {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return xerr.WithMessagef(ErrInvalidObjectId, "id: %v", id)
	}
	_, err = m.col.DeleteOne(ctx, bson.M{"_id": oid})
	return err
}
