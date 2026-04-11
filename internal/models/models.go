package models

import (
	"fmt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type DBModel struct {
	Order OrderModel
}

func InitDB(dataSourceName string) (*DBModel, error) {
	db, err := gorm.Open(sqlite.Open(dataSourceName), &gorm.Config{})

	if err != nil {
		return nil, fmt.Errorf("Migration failed: %v", err)
	}

	err = db.AutoMigrate(&Order{}, &OrderItems{})
	if err != nil {
		return nil, fmt.Errorf("Migration failed: %v", err)
	}

	dbModel := &DBModel{
		Order: OrderModel{DB: db},
	}

	return dbModel, nil
}
