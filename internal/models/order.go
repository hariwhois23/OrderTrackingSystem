package models

import (
	"time"
	"github.com/teris-io/shortid"
	"gorm.io/gorm"
)

var (
	OrderStatuses = []string{"Order Place", "Preparing", "Cooking", "Quality Check", "Ready"}

	PizzaTypes = []string{
		"Margherita",
		"Pepperoni",
		"Detroit Style",
		"Paneer Tikka",
		"Quattro Formaggi",
		//Other food items
		"Marinara",       // Classic vegan (Tomato, Garlic, Oregano)
		"Carbonara",      // White base with egg, pecorino, and guanciale
		"Frutti di Mare", // Seafood (clams, mussels, shrimp)
		"Capricciosa",    // Ham, mushrooms, artichokes, olives
		"Salsiccia",      // Italian sausage and often rapini
		"Calabrese",      // Spicy 'Nduja and red onions
		"Pissaladière",   // French style with caramelized onions and anchovies
		"Lahmacun",       // Middle Eastern "pizza" with minced meat and herbs
		"Tarte Flambée",  // Alsatian thin crust with crème fraîche and lardons
		"Chicken 65",     // Spicy deep-fried chicken fusion
	}

	PizzaSizes = []string{
		"small",
		"medium",
		"large",
		"extra large",
	}
)

type OrderModel struct {
	DB *gorm.DB
}

type Order struct {
	ID           string    `gorm:"primaryKey;size:50" json:"id"`
	Status       string    `gorm:"not null" json:"status"`
	CustomerName string    `gorm:"not null" json:"customerName"`
	Phone        string    `gorm:"not null" json:"phone"`
	Address      string    `gorm:"not null" json:"address"`
	CreatedAt    time.Time `json:"createdAt"`

	// There could be multiple items orderd so slice is used
	Items []OrderItems `gorm:"foreignKey:OrderID" json:"pizzas"`
}

type OrderItems struct {
	ID           string `gorm:"primaryKey;size:50" json:"id"`
	OrderID      string `gorm:"index;size:50;not null" json:"orderID"`
	Size         string `gorm:"not null" json:"size"`
	Pizza        string `gorm:"not null" json:"pizza"`
	Instructions string `json:"instructions"`
}

func (o *Order) BeforeCreate(tx *gorm.DB) error {
	if o.ID == "" {
		o.ID = shortid.MustGenerate()
	}
	return nil
}

//Creating the order

func (o *OrderModel) CreateOrder(order *Order) error {
	return o.DB.Create(order).Error
}

// Getting the order
func (o *OrderModel) GetOrder(id string) (*Order, error) {
	var order Order
	err := o.DB.Preload("Items").First(&order, "id = ?", id).Error
	return &order, err
}
