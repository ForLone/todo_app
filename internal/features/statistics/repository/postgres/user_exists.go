package statistics_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	core_errors "github.com/ForLone/practice_more/internal/core/errors"
	core_postgres_pool "github.com/ForLone/practice_more/internal/core/repository/postgres/pool"
)

func (r *StatisticsRepository) UserExists(ctx context.Context, id int) (error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()
	query := `SELECT id, version, full_name, phone_number FROM todoapp.users 
	WHERE id = $1;`
	row := r.pool.QueryRow(ctx, query, id)
	var model UserModel
	if err := model.Scan(row); err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return fmt.Errorf("user with id='%d': %w", id, core_errors.ErrNotFound)
		}
		return fmt.Errorf("scan error: %w", err)
	}
	return nil
}

