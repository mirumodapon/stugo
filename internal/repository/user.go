package repository

import (
	"context"
	"database/sql"
	"stugo/internal/database"
	"stugo/internal/domain"

	sq "github.com/Masterminds/squirrel"
)

type UserRepo struct {
	db *database.Database
}

func NewUserRepo(db *database.Database) *UserRepo {
	return &UserRepo{
		db: db,
	}
}

func (u *UserRepo) FindUserById(ctx context.Context, userId domain.UserId) (*domain.User, error) {
	sql, args, err := sq.Select(
		"user_id", "email", "name",
		"birthday", "phone", "address",
		"gender", "graduated", "education", "grade", "type",
		"created_at", "updated_at",
	).
		From("users").
		Where(sq.Eq{"user_id": userId}).
		ToSql()

	if err != nil {
		return nil, err
	}

	row := u.db.Db.QueryRowContext(ctx, sql, args...)

	var user domain.User

	err = row.Scan(
		&user.UserId, &user.Email, &user.Name,
		&user.Birthday, &user.Phone, &user.Address,
		&user.Gender, &user.Graduated, &user.Education, &user.Grade, &user.Type,
		&user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (u *UserRepo) FindUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	sql, args, err := sq.Select(
		"user_id", "email", "name",
		"birthday", "phone", "address",
		"gender", "graduated", "education", "grade", "type",
		"created_at", "updated_at",
	).
		From("users").
		Where(sq.Eq{"email": email}).
		ToSql()

	if err != nil {
		return nil, err
	}

	row := u.db.Db.QueryRowContext(ctx, sql, args...)

	var user domain.User

	err = row.Scan(
		&user.UserId, &user.Email, &user.Name,
		&user.Birthday, &user.Phone, &user.Address,
		&user.Gender, &user.Graduated, &user.Education, &user.Grade, &user.Type,
		&user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (u *UserRepo) CreateUser(ctx context.Context, request *domain.CreateUserRequest) error {
	return u.db.WithTx(ctx, func(tx *sql.Tx) error {
		sql, args, err := sq.Insert("users").
			Columns(
				"user_id", "email", "name",
				"birthday", "phone", "address",
				"gender", "graduated", "education", "grade", "type",
			).
			Values(
				request.UserId, request.Email, request.Name,
				request.Birthday, request.Phone, request.Address,
				request.Gender, request.Graduated, request.Education, request.Grade, request.Type,
			).
			ToSql()

		if err != nil {
			return err
		}

		_, err = tx.ExecContext(ctx, sql, args...)

		if err != nil {
			return err
		}

		return nil
	})
}
