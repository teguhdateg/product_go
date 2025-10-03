package entities

import "time"

type Product struct {
	Id          uint
	Name        string
	CategoryId  uint        
	Category    Category    
	CategoryName string     
	Stock       int64
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
