package simulation

// Ch. 31 — reconciling the genesis of the industrial capitalist with the
// historical stage it springs from (#582, R-818496).
//
// A HistoricalStage (Ch. 26) totals the capital formed by its
// primitive-accumulation episodes. IndustrialCapitalGenesis (Ch. 31) totals
// the capital formed by origins and colonial transfers attached to the same
// stage. The latter is a breakdown of how the former was formed, so it can
// never exceed it: capital cannot be formed that the stage never accumulated.

// GenesisReconciliation compares the capital formed according to the stage's
// episodes with the capital formed according to the genesis records.
//
// Unaccounted is the part of the genesis total that the stage does not
// account for (GenesisTotal - StageTotal when positive, otherwise 0).
// Reconciled is true when GenesisTotal <= StageTotal.
type GenesisReconciliation struct {
	StageTotal   Pence `json:"stage_capital_formed_pence"`
	GenesisTotal Pence `json:"genesis_capital_formed_pence"`
	Unaccounted  Pence `json:"unaccounted_pence"`
	Reconciled   bool  `json:"reconciled"`
}

// ReconcileGenesis reports whether the genesis capital recorded for a stage
// fits within the stage's own total capital formed. Pure; no I/O.
func ReconcileGenesis(stage HistoricalStage, genesis IndustrialCapitalGenesis) GenesisReconciliation {
	stageTotal := stage.TotalCapitalFormed()
	genesisTotal := genesis.TotalCapitalFormedPence
	var unaccounted Pence
	if genesisTotal > stageTotal {
		unaccounted = genesisTotal - stageTotal
	}
	return GenesisReconciliation{
		StageTotal:   stageTotal,
		GenesisTotal: genesisTotal,
		Unaccounted:  unaccounted,
		Reconciled:   genesisTotal <= stageTotal,
	}
}
