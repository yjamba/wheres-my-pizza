package models

type Dish struct {
	ID       string
	Name     string
	Duration int
	Status   DishStatus
}

type DishStatus string

const (
	DishPending DishStatus = "pending"
	DishCooking DishStatus = "cooking"
	DishReady   DishStatus = "ready"
	DishFailed  DishStatus = "failed"
)
