package usecase

import (
	"golang-school/internal/entity"

	"github.com/go-playground/validator/v10"
)

type StudentUsecase interface {
	Create(student *entity.Student) error
	GetAll() ([]entity.Student, error)
	GetByID(id uint) (*entity.Student, error)
	Update(student *entity.Student) error
	Delete(id uint) error
}

type studentUsecase struct {
	repo interface {
		Create(student *entity.Student) error
		FindAll() ([]entity.Student, error)
		FindByID(id uint) (*entity.Student, error)
		Update(student *entity.Student) error
		Delete(id uint) error
	}
	validate *validator.Validate
}

func NewStudentUsecase(r interface {
	Create(student *entity.Student) error
	FindAll() ([]entity.Student, error)
	FindByID(id uint) (*entity.Student, error)
	Update(student *entity.Student) error
	Delete(id uint) error
}, v *validator.Validate) StudentUsecase {
	return &studentUsecase{repo: r, validate: v}
}

func (u *studentUsecase) Create(student *entity.Student) error {
	if err := u.validate.Struct(student); err != nil {
		return err
	}
	return u.repo.Create(student)
}

func (u *studentUsecase) GetAll() ([]entity.Student, error) {
	return u.repo.FindAll()
}

func (u *studentUsecase) GetByID(id uint) (*entity.Student, error) {
	return u.repo.FindByID(id)
}

func (u *studentUsecase) Update(student *entity.Student) error {
	if err := u.validate.Struct(student); err != nil {
		return err
	}
	return u.repo.Update(student)
}

func (u *studentUsecase) Delete(id uint) error {
	return u.repo.Delete(id)
}
