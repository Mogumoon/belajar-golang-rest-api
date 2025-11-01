package repository

import "shellrean.id/belajar-golang-rest-api/domain"
import "context"

type CustomerRepository struct {
}

func NewCustomer() domain.CustomerRepository {
	return &CustomerRepository{}
}

func (cr CustomerRepository) FindByAll(ctx context.Context)([]domain.Customer, error){
	//TODO implement me
	panic("implement me")
}

func (cr CustomerRepository) FindById(ctx context.Context, id string)(domain.Customer, error){
	//TODO implement me
	panic("implement me")
}

func (cr CustomerRepository) Save(ctx context.Context, c *domain.Customer)error{
	//TODO implement me
	panic("implement me")
}

func (cr CustomerRepository) Upadete(ctx context.Context, c *domain.Customer)error{
	//TODO implement me
	panic("implement me")
}

func (cr CustomerRepository) Delete(ctx context.Context, id string)error{
	//TODO implement me
	panic("implement me")
}