package repositories

import (
	"context"
	"server/internal/database"
	"server/internal/models"
)

type UserRepository struct {
	dbService *database.Service
}

func NewUserRepository(db *database.Service) *UserRepository {
	return &UserRepository{dbService: db}
}

func (r *UserRepository) CreateUser(ctx context.Context, u models.User) (models.User, error) {
	var user models.User

	err := r.dbService.DB.QueryRowxContext(ctx, "insert into \"users\"(firstname, lastname, email, password_hash) values ($1, $2, $3, $4) returning id, firstname,lastname,email, password_hash", u.FirstName, u.LastName, u.Email, u.Password).StructScan(&user)

	return user, err
}

func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (models.User, error) {
	var user models.User

	err := r.dbService.DB.GetContext(ctx, &user, "select (id, firstname, lastname, email, password_hash) from \"users\" where email = $1", email)

	return user, err
}
