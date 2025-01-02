package object

import (
	"fmt"
	"simulation-soiree/source/pkg/position"
)

// StandType represents different types of stands
type StandType string

const (
	BAR        StandType = "Bar"
	VIP_BAR    StandType = "VIP Bar"
	FOOD_STAND StandType = "Food Stand"
)

// Consumable represents items that can be consumed (food, drinks)
type Consumable struct {
	Name              string
	Price             float64
	DrunkennessEffect float64 // How much it affects drunkenness (0 for food)
	SatietyEffect     float64 // How much it reduces hunger
}

// StandState tracks the current state of a stand
type StandState struct {
	CurrentCustomers int     // Number of customers currently being served
	QueueLength      int     // Number of customers waiting
	EfficiencyRate   float64 // How efficiently the stand is operating (0-1)
}

// Stand represents a service point where participants can obtain consumables
type Stand struct {
	Type            StandType
	Price           float64
	ServiceCapacity int
	Position        position.Position
	Consumables     []*Consumable // Available items at this stand
	State           StandState
}

// AddConsumable adds a new consumable to the stand
func (s *Stand) AddConsumable(c *Consumable) {
	s.Consumables = append(s.Consumables, c)
}

// GetConsumableByName returns a consumable by its name
func (s *Stand) GetConsumableByName(name string) *Consumable {
	for _, c := range s.Consumables {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// CanServeMore checks if the stand can serve more customers
func (s *Stand) CanServeMore() bool {
	return s.State.CurrentCustomers < s.ServiceCapacity
}

// UpdateState updates the stand's efficiency rate
func (s *Stand) UpdateState() {
	s.State.EfficiencyRate = float64(s.State.CurrentCustomers) / float64(s.ServiceCapacity)
}

func (s Stand) String() string {
	consumablesStr := ""
	for i, c := range s.Consumables {
		if i > 0 {
			consumablesStr += ", "
		}
		consumablesStr += c.Name
	}

	return fmt.Sprintf("Stand{Type: %s, Price: %.2f, ServiceCapacity: %d, Position: %v, Consumables: [%s]}",
		s.Type, s.Price, s.ServiceCapacity, s.Position, consumablesStr)
}

func (c Consumable) String() string {
	return fmt.Sprintf("Consumable{Name: %s, Price: %.2f, DrunkennessEffect: %.1f, SatietyEffect: %.1f}",
		c.Name, c.Price, c.DrunkennessEffect, c.SatietyEffect)
}
