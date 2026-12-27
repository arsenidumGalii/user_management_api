package services

import (
	"fmt"
	"user_managment_api/internal/model"
)

type Role = model.Role
type RoleFilter = model.RoleFilter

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
		return nil, fmt.Errorf("can not get role by id: %w", err)
	}
	role := entity.(*Role)
	return role, nil
}

func (serv *Service) FindRole(roleFilter RoleFilter) ([]Role, error) {
	entities, err := serv.RoleRep.FindRow(&roleFilter)
	if err != nil {
		return nil, fmt.Errorf("can not	find role: %w", err)
	}
	roles := make([]Role, 5)
	for _, entity := range entities {
		role, ok := entity.(Role)
		if !ok {
			return nil, nil //переделать
		}
		roles = append(roles, role)
	}
	return roles, nil
}
