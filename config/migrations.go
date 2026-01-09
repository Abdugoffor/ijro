package config

import (
	category_model "ijro-nazorat/modul/category/model"
	"log"
)

func RunMigrations() {
	models := []interface{}{
		&category_model.Category{},
	}

	err := DB.AutoMigrate(models...)
	{
		if err != nil {
			log.Println("❌ failed to migrate models:", err)
		}
	}

	log.Println("✅ Migrations completed")
}
