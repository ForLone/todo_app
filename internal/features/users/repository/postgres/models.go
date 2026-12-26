package users_postgres_repository

import (
	"github.com/ForLone/practice_more/internal/core/domain"
	core_postgres_pool "github.com/ForLone/practice_more/internal/core/repository/postgres/pool"
)


type UserModel struct{
	ID int
	Version int
	FullName string
	PhoneNumber *string
}

func (m *UserModel) Scan(row core_postgres_pool.Row) error {
	return row.Scan(
		&m.ID,
		&m.Version,
		&m.FullName,
		&m.PhoneNumber,
	)
}

func (m *UserModel) modelToDomain() domain.User{
	return domain.NewUser(
		m.ID,
		m.Version,
		m.FullName,
		m.PhoneNumber,
	)
}

func modelsToDomains(models []UserModel) []domain.User{
	domains := make([]domain.User, len(models))
	for i, model := range models{
		domains[i] = model.modelToDomain()
	}
	return domains
}	