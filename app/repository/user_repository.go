package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"stokku/app/model"
)

type UserRepository interface {
	FindAll(ctx context.Context, q model.ListQuery) ([]model.User, int, error)
	FindByID(ctx context.Context, id int) (model.User, error)
	FindByUsername(ctx context.Context, username string) (model.User, error)
	Create(ctx context.Context, user model.User) (model.User, error)
	Update(ctx context.Context, user model.User) (model.User, error)
	UpdateRole(ctx context.Context, userID, roleID int) (model.User, error)
	Deactivate(ctx context.Context, id int) error
	ExistsAdmin(ctx context.Context) (bool, error)
}

type userRepository struct{ pool *pgxpool.Pool }

func NewUserRepository(pool *pgxpool.Pool) UserRepository {
	return &userRepository{pool: pool}
}

const userSelect = `SELECT u.id, u.role_id, r.name, u.username, u.email,
	u.password_hash, u.is_active, u.created_at
	FROM users u JOIN roles r ON r.id = u.role_id`

func scanUser(row scanner) (model.User, error) {
	var u model.User
	err := row.Scan(&u.ID, &u.RoleID, &u.Role, &u.Username, &u.Email,
		&u.Password, &u.IsActive, &u.CreatedAt)
	return u, err
}

func (r *userRepository) FindByID(ctx context.Context, id int) (model.User, error) {
	u, err := scanUser(r.pool.QueryRow(ctx, userSelect+" WHERE u.id = $1", id))
	return u, mapError(err)
}

func (r *userRepository) FindByUsername(ctx context.Context, username string) (model.User, error) {
	u, err := scanUser(r.pool.QueryRow(ctx,
		userSelect+" WHERE LOWER(u.username) = LOWER($1)", username))
	return u, mapError(err)
}

var userSortColumns = map[string]string{
	"id": "u.id", "username": "u.username", "email": "u.email", "created_at": "u.created_at",
}

func (r *userRepository) FindAll(ctx context.Context, q model.ListQuery) ([]model.User, int, error) {
	where, args := "WHERE 1=1", []any{}
	if q.Search != "" {
		args = append(args, "%"+q.Search+"%")
		where += fmt.Sprintf(" AND (u.username ILIKE $%d OR u.email ILIKE $%d)", len(args), len(args))
	}
	if q.IsActive != nil {
		args = append(args, *q.IsActive)
		where += fmt.Sprintf(" AND u.is_active = $%d", len(args))
	}

	var total int
	countSQL := "SELECT COUNT(*) FROM users u " + where
	if err := r.pool.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, q.Limit, (q.Page-1)*q.Limit)
	sql := fmt.Sprintf("%s %s ORDER BY %s %s LIMIT $%d OFFSET $%d",
		userSelect, where, sortColumn(userSortColumns, q.Sort), orderDir(q.Order),
		len(args)-1, len(args))
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []model.User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, u)
	}
	return items, total, rows.Err()
}

func (r *userRepository) Create(ctx context.Context, user model.User) (model.User, error) {
	var id int
	err := r.pool.QueryRow(ctx,
		`INSERT INTO users (role_id, username, email, password_hash)
		 VALUES ($1, $2, $3, $4) RETURNING id`,
		user.RoleID, user.Username, user.Email, user.Password,
	).Scan(&id)
	if err != nil {
		return model.User{}, mapError(err)
	}
	return r.FindByID(ctx, id)
}

func (r *userRepository) Update(ctx context.Context, user model.User) (model.User, error) {
	var id int
	err := r.pool.QueryRow(ctx,
		`UPDATE users SET username = $1, email = $2, password_hash = $3, is_active = $4
		 WHERE id = $5 RETURNING id`,
		user.Username, user.Email, user.Password, user.IsActive, user.ID,
	).Scan(&id)
	if err != nil {
		return model.User{}, mapError(err)
	}
	return r.FindByID(ctx, id)
}

func (r *userRepository) UpdateRole(ctx context.Context, userID, roleID int) (model.User, error) {
	var id int
	err := r.pool.QueryRow(ctx,
		`UPDATE users SET role_id = $1 WHERE id = $2 RETURNING id`,
		roleID, userID,
	).Scan(&id)
	if err != nil {
		return model.User{}, mapError(err)
	}
	return r.FindByID(ctx, userID)
}

func (r *userRepository) Deactivate(ctx context.Context, id int) error {
	tag, err := r.pool.Exec(ctx, `UPDATE users SET is_active = FALSE WHERE id = $1`, id)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *userRepository) ExistsAdmin(ctx context.Context) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS (
			SELECT 1 FROM users u JOIN roles r ON r.id = u.role_id
			WHERE r.name = 'admin'
		)`).Scan(&exists)
	return exists, err
}
