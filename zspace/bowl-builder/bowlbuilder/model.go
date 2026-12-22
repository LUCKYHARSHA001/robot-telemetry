package bowlbuilder

type Status string

const(
	StatusIdle Status="idle"
	StatusDispensing Status="dispensing"
	StatusFault Status="fault"
)

type Dispenser struct{
	ID string
	Ingredient string
	TempC float64
	HumidityPct float64
	RemainingG float64
}

type BowlBuilder struct{
	ID string
	Status Status
	BatteryPct float64
	Dispensers []Dispenser
	LastPortionG map[string]float64
}

func NewBowlBuilder(id string,dispensers []Dispenser)*BowlBuilder{
	return &BowlBuilder{
		ID: id,
		Status: StatusIdle,
		BatteryPct: 100.0,
		Dispensers: dispensers,
		LastPortionG: make(map[string]float64),
	}
}