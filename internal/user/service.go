package user

import "context"

type UserService struct {
	repo *UserRepo
}

func NewUserService(repo *UserRepo) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) Create(ctx context.Context, user UserRequest) (*User, error) {
	u := &User{
		Name:       user.Name,
		SecondName: user.SecondName,
		Email:      user.Email,
		Age:        user.Age,
	}
	if err := s.repo.Create(ctx, u); err != nil {
		return nil, err
	}

	return u, nil
}

func (s *UserService) GetAll(ctx context.Context) ([]User, error) {
	return s.repo.GetAll(ctx)
}

func (s *UserService) GetByID(ctx context.Context, id uint) (User, error) {
	user, err := s.repo.GetByID(ctx, id)
	return user, err
}

func (s *UserService) GetAllWithFilters(ctx context.Context, f UserRequestFilter) ([]User, error) {
	f.Normalize()
	return s.repo.GetAllWithFilters(ctx, f)
}
