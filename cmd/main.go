package main

import (
	"awesomeProject/internal/database"
	"awesomeProject/internal/ui"
	"fmt"
	"log"

	"fyne.io/fyne/v2/app"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	dsn := "host=localhost user=postgres password='postgres' dbname='Kursach Sclad' port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Ошибка подключения к базе данных: ", err)
	}
	fmt.Println("Подключение к базе 'Kursach Sclad' выполнено успешно!")
	repo := database.NewRepository(db)
	myApp := app.New()
	ui.ShowMainWindow(myApp, repo)
}
