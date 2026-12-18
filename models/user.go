package models

import (
	"context"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
)

type Role string

const (
	RoleAdmin   Role = "admin"
	RoleTeacher Role = "irakaslea"
	RoleStudent Role = "ikaslea"
	RoleStaff   Role = "langilea"
	RoleIntern  Role = "bekaduna"
)

var Roles = []Role{RoleAdmin, RoleTeacher, RoleStudent, RoleStaff, RoleIntern}

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	Role            Role       `json:"role" db:",default"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	APIToken        *string    `json:"-" db:"api_token"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

var _ auth.Authenticatable = User{}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func (u User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

func (u User) HasRole(roles ...Role) bool {
	return slices.Contains(roles, u.Role)
}

// BooksForOthers reports whether the user may make a reservation on someone else's behalf
// or for a group: the people who run the loans service.
func (u User) BooksForOthers() bool {
	return u.HasRole(RoleAdmin, RoleStaff, RoleIntern)
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func ManageInventory() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.HasRole(RoleAdmin, RoleStaff))
	}
}

func HandleDesk() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.HasRole(RoleAdmin, RoleStaff, RoleIntern))
	}
}

// ReturnWholeLoans lets staff close a loan without scanning each unit. Interns check every
// unit in one by one.
func ReturnWholeLoans() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.HasRole(RoleAdmin, RoleStaff))
	}
}

// SeeAllReservations decides whose reservations the home page lists.
func SeeAllReservations() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.HasRole(RoleAdmin, RoleStaff, RoleIntern))
	}
}

// EditReservations covers reassigning existing reservations and booking for other people.
func EditReservations() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin())
	}
}

func ReviewReservations() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin())
	}
}

func ViewStatistics() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.HasRole(RoleAdmin, RoleStaff, RoleTeacher))
	}
}

func ManageUsers() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin())
	}
}

// ManageModules covers the list of modules and assigning reservations to them.
func ManageModules() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin())
	}
}

func ManageSpaces() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin())
	}
}
