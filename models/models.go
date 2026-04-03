package models

import "gorm.io/gorm"

type Author struct {
	gorm.Model
	Name  string `json:"name" gorm:"not null" binding:"required"`
	Email string `json:"email" gorm:"unique"`
	Books []Book `json:"books,omitempty" gorm:"foreignKey:AuthorID"`
}

type Category struct {
	gorm.Model
	Name  string `json:"name" gorm:"not null;unique" binding:"required"`
	Books []Book `json:"books,omitempty" gorm:"foreignKey:CategoryID"`
}

type Book struct {
	gorm.Model
	Title      string   `json:"title" gorm:"not null" binding:"required"`
	ISBN       string   `json:"isbn" gorm:"unique"`
	Price      float64  `json:"price" gorm:"not null" binding:"required,min=0"`
	Stock      int      `json:"stock" gorm:"default:0"`
	AuthorID   uint     `json:"author_id" binding:"required"`
	Author     Author   `json:"author,omitempty" gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	CategoryID uint     `json:"category_id" binding:"required"`
	Category   Category `json:"category,omitempty" gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}
