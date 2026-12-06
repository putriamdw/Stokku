package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"stokku/app/model"
)

type RoleRepository interface {
	List(ctx context.Context) ([]model.Role, error)
	FindByID(ctx context.Context, id int) (model.Role, error)
	FindByName(ctx context.Context, name string) (model.Role, error)
	Create(ctx context.Context, name string) (model.Role, error)
	Update(ctx context.Context, id int, name string) (model.Role, error)
	Delete(ctx context.Context, id int) error
	CountUsers(ctx context.Context, roleID int) (int, error)
	LoadPermissions(ctx context.Context) (map[string][]string, error)
}

type roleRepository struct{ pool *pgxpool.Pool }

func NewRoleRepository(pool *pgxpool.Pool) RoleRepository {
	return &roleRepository{pool: pool}
}

func (r *roleRepository) List(ctx context.Context) ([]model.Role, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, name FROM roles ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []model.Role{}
	for rows.Next() {
		var role model.Role
		if err := rows.Scan(&role.ID, &role.Name); err != nil {
			return nil, err
		}
		items = append(items, role)
	}
	return items, rows.Err()
}

func (r *roleRepository) FindByID(ctx context.Context, id int) (model.Role, error) {
	var role model.Role
	err := r.pool.QueryRow(ctx,
		`SELECT id, name FROM roles WHERE id = $1`, id).Scan(&role.ID, &role.Name)
	return role, mapError(err)
}

func (r *roleRepository) FindByName(ctx context.Context, name string) (model.Role, error) {
	var role model.Role
	err := r.pool.QueryRow(ctx,
		`SELECT id, name FROM roles WHERE name = $1`, name).Scan(&role.ID, &role.Name)
	return role, mapError(err)
}

func (r *roleRepository) Create(ctx context.Context, name string) (model.Role, error) {
	var role model.Role
	err := r.pool.QueryRow(ctx,
		`INSERT INTO roles (name) VALUES ($1) RETURNING id, name`, name,
	).Scan(&role.ID, &role.Name)
	return role, mapError(err)
}

func (r *roleRepository) Update(ctx context.Context, id int, name string) (model.Role, error) {
	var role model.Role
	err := r.pool.QueryRow(ctx,
		`UPDATE roles SET name = $1 WHERE id = $2 RETURNING id, name`, name, id,
	).Scan(&role.ID, &role.Name)
	return role, mapError(err)
}

func (r *roleRepository) Delete(ctx context.Context, id int) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM roles WHERE id = $1`, id)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *roleRepository) CountUsers(ctx context.Context, roleID int) (int, error) {
	var total int
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM users WHERE role_id = $1`, roleID).Scan(&total)
	return total, err
}

// LoadPermissions memakai LEFT JOIN agar role tanpa permission tetap dimuat.
func (r *roleRepository) LoadPermissions(ctx context.Context) (map[string][]string, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT r.name, COALESCE(rp.permission_name, '')
		 FROM roles r
		 LEFT JOIN role_permissions rp ON rp.role_id = r.id
		 ORDER BY r.name, rp.permission_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	perms := map[string][]string{}
	for rows.Next() {
		var role, permission string
		if err := rows.Scan(&role, &permission); err != nil {
			return nil, err
		}
		if _, ok := perms[role]; !ok {
			perms[role] = []string{}
		}
		if permission != "" {
			perms[role] = append(perms[role], permission)
		}
	}
	return perms, rows.Err()
}
