package repository

import (
	"context"
	"database/sql"
	"fmt"
	"fuel-go/core/domain"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/gin-gonic/gin"
)

type RegRepository struct {
	db *DB
}

func NewRegRepository(db *DB) *RegRepository {
	return &RegRepository{
		db,
	}
}

func (r *RegRepository) CreateReg(c *gin.Context, reg *domain.Reg) (*domain.Reg, error) {
	countQuery := psql.Select("count(email)").From("users").Where(squirrel.Eq{"email": reg.Email})
	countSql, countArgs, err := countQuery.ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build count query: %w", err)
	}

	var count int
	err = r.db.QueryRow(c.Request.Context(), countSql, countArgs...).Scan(&count)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to execute count query: %w", err)
	}

	if count > 0 {
		return nil, err
	}
	query := psql.Insert("users").
		Columns("name", "phone", "email", "password").
		Values(reg.Name, reg.Phone, reg.Email, reg.Password).
		Suffix("ON CONFLICT (email) DO NOTHING")
	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	_, err = r.db.Exec(c, sql, args...)
	if err != nil {
		return nil, err
	}
	return reg, nil
}

func (r *RegRepository) Login(gctx *gin.Context, Email string, Password string) int {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// ----------------------------
	// STEP 1: Check email exists
	// ----------------------------
	var storedPassword string

	query, args, err := psql.
		Select("password").
		From("users").
		Where(squirrel.Eq{"email": Email}).
		ToSql()

	if err != nil {
		return 1
	}

	err = r.db.QueryRow(ctx, query, args...).Scan(&storedPassword)

	if err != nil {
		if err == sql.ErrNoRows {
			// email not found
			return 3
		}
		return 1
	}

	// ----------------------------
	// STEP 2: Compare password
	// ----------------------------
	if storedPassword != Password {
		return 2
	}

	// ----------------------------
	// SUCCESS
	// ----------------------------
	return 4
}

