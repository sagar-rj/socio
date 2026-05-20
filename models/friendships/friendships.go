package friendships

import (
	"context"
	"fmt"
	"socio/internals/database"
	"socio/internals/dto"
	"socio/models/users"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Friendships struct {
	gorm.Model
	UserID   uuid.UUID `gorm:"uniqueIndex:idx_user_friend" json:"user_id"`
	FriendID uuid.UUID `gorm:"uniqueIndex:idx_user_friend" json:"friend_id"`

	User   users.Users `gorm:"foreignKey:UserID;references:ID" json:"-"`
	Friend users.Users `gorm:"foreignKey:FriendID;references:ID" json:"-"`

	Friends    *dto.Friends     `gorm:"-"`
	AllFriends []dto.AllFriends `gorm:"-"`
}

func New() *Friendships {
	return &Friendships{}
}

func (f *Friendships) Create(ctx context.Context) error {
	if err := database.Client().Table("friendships").Create(&f.Friends).Error; err != nil {
		fmt.Printf("Unable to create friend: %v", err)
		return err
	}

	return nil
}

func (f *Friendships) Get(ctx context.Context) error {
	if err := database.Client().Table("friendships").
		Where("user_id = ?", f.UserID).
		Find(&f.AllFriends).Error; err != nil {
		fmt.Printf("Unable to find friends: %v", err)
		return err
	}

	return nil
}

func (f *Friendships) Delete(ctx context.Context) error {
	tx := database.Client().
		Where("user_id = ?", f.UserID).
		Where("friend_id = ?", f.FriendID).
		Unscoped().
		Delete(&Friendships{})
	if tx.Error != nil {
		fmt.Printf("Error deleting friendship: %v\n", tx.Error)
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
