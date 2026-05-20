package friendships

import (
	"context"
	"encoding/json"
	"fmt"
	"socio/internals/cache"
	"socio/internals/dto"
	"socio/models/friendships"
	"time"

	"github.com/google/uuid"
)

type Friends struct {
	UserID   uuid.UUID
	FriendID uuid.UUID

	Friends *dto.Friends

	AllFriends []dto.AllFriends
}

func New() *Friends {
	return &Friends{}
}

func (f *Friends) Create(ctx context.Context) {
	m := friendships.New()

	m.Friends = f.Friends

	m.Create(ctx)

	if f.Friends != nil {
		f.Friends.UpdatedAt = nil
	}
}

func (f *Friends) GetAll(ctx context.Context) error {
	if f == nil {
		fmt.Println("Friends receiver is nil")
		return nil
	}

	if cache.Client() != nil {
		val, err := cache.Client().Get(ctx, f.UserID.String()).Result()
		if val != "" && err == nil {
			json.Unmarshal([]byte(val), &f.AllFriends)
			return nil
		}
	}

	m := friendships.New()

	if m == nil {
		fmt.Println("friendships.new() returned nil")
		return nil
	}

	m.UserID = f.UserID

	if err := m.Get(ctx); err != nil {
		fmt.Println(err)
		return nil
	}

	f.AllFriends = m.AllFriends

	if cache.Client() != nil {
		b, _ := json.Marshal(f.AllFriends)
		if err := cache.Client().Set(ctx, f.UserID.String(), b, 24*time.Hour).Err(); err != nil {
			fmt.Println("error setting up cache for friends: ", err)
		}
	}

	return nil
}

func (u *Friends) Delete(ctx context.Context) error {
	m := friendships.New()
	m.UserID = u.UserID
	m.FriendID = u.FriendID

	if err := m.Delete(ctx); err != nil {
		return err
	}

	return nil
}
