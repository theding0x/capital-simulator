package observatory

import (
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/simulation"
)

// seedField is the field of 14 capitals exactly as the Atlas loads it at boot
// (store migrations 00034, 00064, 00069, 00106 and 00115).
func seedField() []circulation.FieldCapital {
	return append(seedTowns(), circulation.FieldCapital{ID: farmID, TotalPence: 400000, MoneyPence: 80000, ProductionPence: 240000, CommodityPence: 80000, CostPricePence: 320000, SurplusPence: 80000, Status: "active", TurnoverNumber: 1})
}

// seedTowns is the field without farming.
func seedTowns() []circulation.FieldCapital {
	return []circulation.FieldCapital{
		{ID: "5eed000000000000000401", TotalPence: 500000, MoneyPence: 100000, ProductionPence: 300000, CommodityPence: 100000, CostPricePence: 400000, SurplusPence: 80000, Status: "active", TurnoverNumber: 5},
		{ID: "5eed000000000000009001", TotalPence: 200000, MoneyPence: 40000, ProductionPence: 120000, CommodityPence: 40000, CostPricePence: 150000, SurplusPence: 45000, Status: "active", TurnoverNumber: 8},
		{ID: "5eed000000000000009011", TotalPence: 600000, MoneyPence: 120000, ProductionPence: 360000, CommodityPence: 120000, CostPricePence: 480000, SurplusPence: 24000, Status: "active", TurnoverNumber: 2},
		{ID: "5eed000000000000009021", TotalPence: 350000, MoneyPence: 70000, ProductionPence: 210000, CommodityPence: 70000, CostPricePence: 280000, SurplusPence: 42000, Status: "active", TurnoverNumber: 4},
		{ID: "5eed000000000000009101", TotalPence: 80000, MoneyPence: 20000, ProductionPence: 40000, CommodityPence: 20000, CostPricePence: 60000, SurplusPence: 24000, Status: "active", TurnoverNumber: 12},
		{ID: "5eed000000000000009111", TotalPence: 60000, MoneyPence: 12000, ProductionPence: 36000, CommodityPence: 12000, CostPricePence: 45000, SurplusPence: 20000, Status: "active", TurnoverNumber: 6},
		{ID: "5eed000000000000009121", TotalPence: 180000, MoneyPence: 36000, ProductionPence: 108000, CommodityPence: 36000, CostPricePence: 135000, SurplusPence: 39000, Status: "active", TurnoverNumber: 4},
		{ID: "5eed000000000000009131", TotalPence: 120000, MoneyPence: 24000, ProductionPence: 72000, CommodityPence: 24000, CostPricePence: 90000, SurplusPence: 27000, Status: "active", TurnoverNumber: 3},
		{ID: "5eed000000000000009141", TotalPence: 300000, MoneyPence: 60000, ProductionPence: 180000, CommodityPence: 60000, CostPricePence: 240000, SurplusPence: 36000, Status: "active", TurnoverNumber: 4},
		{ID: "5eed000000000000009151", TotalPence: 450000, MoneyPence: 90000, ProductionPence: 270000, CommodityPence: 90000, CostPricePence: 360000, SurplusPence: 36000, Status: "active", TurnoverNumber: 3},
		{ID: "5eed000000000000009161", TotalPence: 800000, MoneyPence: 160000, ProductionPence: 480000, CommodityPence: 160000, CostPricePence: 640000, SurplusPence: 30000, Status: "active", TurnoverNumber: 2},
		{ID: "5eed000000000000009171", TotalPence: 700000, MoneyPence: 140000, ProductionPence: 420000, CommodityPence: 140000, CostPricePence: 560000, SurplusPence: 22000, Status: "active", TurnoverNumber: 1},
		{ID: "5eed000000000000009181", TotalPence: 900000, MoneyPence: 180000, ProductionPence: 540000, CommodityPence: 180000, CostPricePence: 720000, SurplusPence: 30000, Status: "active", TurnoverNumber: 1},
	}
}

func seedEconomy() economy {
	return newEconomy(simulation.NewAbodeState(), seedField())
}

func townEconomy() economy {
	return newEconomy(simulation.NewAbodeState(), seedTowns())
}
