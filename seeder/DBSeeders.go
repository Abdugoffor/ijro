package seeder

import "log"

func DBSeeders() {
	log.Println("✅ Run Seeders")
	CategorySeeder()
}
