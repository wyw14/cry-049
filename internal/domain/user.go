package domain

import (
	"context"
	"time"
)

type Role string

const (
	RoleAdmin    Role = "admin"
	RoleReviewer Role = "reviewer"
	RoleDesigner Role = "designer"
	RoleVisitor  Role = "visitor"
)

type User struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      Role      `json:"role"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

func (u *User) CanCreateAsset() bool {
	return u.Role == RoleAdmin || u.Role == RoleDesigner
}

func (u *User) CanManageColorCard() bool {
	return u.Role == RoleAdmin || u.Role == RoleDesigner
}

func (u *User) CanSubmitScheme() bool {
	return u.Role == RoleAdmin || u.Role == RoleDesigner
}

func (u *User) CanApproveScheme() bool {
	return u.Role == RoleAdmin || u.Role == RoleReviewer
}

func (u *User) CanReviewExport() bool {
	return u.Role == RoleAdmin || u.Role == RoleReviewer
}

func (u *User) CanApproveExport() bool {
	return u.Role == RoleAdmin
}

func (u *User) CanMergeAsset() bool {
	return u.Role == RoleAdmin
}

func (u *User) CanDeprecateAsset() bool {
	return u.Role == RoleAdmin
}

func (u *User) CanResolveRisk() bool {
	return u.Role == RoleAdmin || u.Role == RoleReviewer
}

type UserRepository interface {
	Get(ctx context.Context, id string) (*User, error)
	List(ctx context.Context) ([]*User, error)
	Upsert(ctx context.Context, u *User) error
}
