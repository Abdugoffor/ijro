package seeder

import (
	"ijro-nazorat/config"
	category_model "ijro-nazorat/modul/category/model"
	"log"
)

func CategorySeeder() {
	categories := []category_model.Category{
		{Name: "Electronics", IsActive: true},
		{Name: "Clothing", IsActive: true},
		{Name: "Home", IsActive: true},
		{Name: "Beauty", IsActive: true},
		{Name: "Sports", IsActive: true},
		{Name: "Toys", IsActive: true},
		{Name: "Toys1", IsActive: true},
		{Name: "Toys2", IsActive: true},
		{Name: "Toys3", IsActive: true},
		{Name: "Toys4", IsActive: true},
		{Name: "Toys54", IsActive: true},
		{Name: "Toys6", IsActive: true},
		{Name: "Toys6", IsActive: true},
		{Name: "Toys6", IsActive: true},
		{Name: "Toys6", IsActive: true},
		{Name: "Toys6", IsActive: true},
		{Name: "Toys6", IsActive: true},
		{Name: "Toys6", IsActive: true},
		{Name: "Toys6", IsActive: true},
		{Name: "Toys6", IsActive: true},
		{Name: "Toys6", IsActive: true},
		{Name: "Toys6", IsActive: true},
		{Name: "Toys6", IsActive: true},
		{Name: "Toys6", IsActive: true},
		{Name: "Toys6", IsActive: true},
		{Name: "Toys6", IsActive: true},
	}

	for _, cat := range categories {
		config.DB.Create(&cat)
	}

	log.Println("✅ CategorySeeder completed")
}
