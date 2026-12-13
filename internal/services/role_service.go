package services

import (
	"custom_http_api/internal/model"
	"fmt"
)

type Role = model.Role

// создает роль пользователя в репозитории
func (serv *Service) CreateRole(r *Role) error {
	err := serv.RoleRep.CreateRow(r)
	if err != nil {
		return fmt.Errorf("can not create role: %w", err)
	}
	return nil
}

// запрашивает роль пользователя в репозитории
func (serv *Service) GetRoleByID(id int) (*Role, error) {
	entity, err := serv.RoleRep.GetRow(id)
	if err != nil {
		return nil, fmt.Errorf("can not get user by id: %w", err)
	}
	role := entity.(*Role)
	return role, nil
}
