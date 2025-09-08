package repository

import (
	"golang-school/internal/entity"

	"gorm.io/gorm"
)

type StudentRepository interface {
	Create(student *entity.Student) error
	FindAll() ([]entity.Student, error)
	FindByID(id uint) (*entity.Student, error)
	Update(student *entity.Student) error
	Delete(id uint) error
}

type studentRepository struct {
	db *gorm.DB
}

func NewStudentRepository(db *gorm.DB) StudentRepository {
	return &studentRepository{db}
}

func (r *studentRepository) Create(student *entity.Student) error {
	return r.db.Create(student).Error
}

func (r *studentRepository) FindAll() ([]entity.Student, error) {
	var students []entity.Student
	result := r.db.Find(&students)
	if result.Error != nil {
		return nil, result.Error
	}
	println("DEBUG: jumlah data ditemukan =", len(students))
	return students, nil
}

func (r *studentRepository) FindByID(id uint) (*entity.Student, error) {
	var student entity.Student
	err := r.db.First(&student, id).Error
	if err != nil {
		return nil, err
	}
	return &student, nil
}

func (r *studentRepository) Update(student *entity.Student) error {
	return r.db.Save(student).Error
}

func (r *studentRepository) Delete(id uint) error {
	return r.db.Delete(&entity.Student{}, id).Error
}
