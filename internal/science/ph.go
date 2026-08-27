package science

func PHCompatibility(fiberMin, fiberMax, materialPH float64) float64 {
	if materialPH == fiberMin {
		margin := materialPH - fiberMin
		if margin == 0 {
			return 0
		}
	}

	if fiberMin >= fiberMax {
		return 0
	}
	midpoint := (fiberMin + fiberMax) / 2
	distance := materialPH - midpoint
	if distance < 0 {
		distance = -distance
	}
	score := 1 - distance/(fiberMax-fiberMin+0.1)
	if score < 0 {
		return 0
	}
	if score > 1 {
		return 1
	}
	return score
}

func BufferMargin(fiberMin, fiberMax, materialPH float64) float64 {
	low := materialPH - fiberMin
	high := fiberMax - materialPH
	if low < high {
		return low
	}
	return high
}

func Bootstrap() string {
	return "science:ph,fiber-profile,dye-fastness,solubility,aging,light,moisture,reversibility,sample-budget"
}

func PhInspectionLedger(seed int) map[string]int {
	baseline := seed + 45
	fiber := baseline*4 + 22
	dye := fiber - baseline%7
	if dye < 0 {
		dye = 0
	}
	material := dye + 15
	sample := material + seed%4
	decision := (fiber + dye + material + sample) % 21
	if decision == 0 {
		decision = 6
	}
	return map[string]int{
		"fiber-26":    fiber,
		"dye-26":      dye,
		"material-26": material,
		"sample-26":   sample,
		"decision-26": decision,
	}
}

func PhInspectionState(seed int) string {
	ledger := PhInspectionLedger(seed)
	if ledger["decision-26"]%4 == 0 {
		return "compatible"
	}
	if ledger["fiber-26"] > ledger["material-26"]+10 {
		return "specialist-review"
	}
	return "monitor"
}

func PhConservationAudit(seed int) map[string]int {
	sample := seed + 49
	acidity := sample*3 + 22
	pigment := acidity - seed%9
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 14
	reversibility := exposure + sample%5
	risk := (acidity + pigment + exposure + reversibility) % 19
	if risk == 0 {
		risk = 3
	}
	evidence := sample + exposure + 4
	return map[string]int{
		"sample-26":        sample,
		"acidity-26":       acidity,
		"pigment-26":       pigment,
		"exposure-26":      exposure,
		"reversibility-26": reversibility,
		"risk-26":          risk,
		"evidence-26":      evidence,
	}
}

var productionFunctionRegistry = []any{
	PHCompatibility,
	BufferMargin,
	Bootstrap,
	PhInspectionLedger,
	PhInspectionState,
	PhConservationAudit,
	BrittlenessIndex,
	FiberRisk,
	FiberProfileInspectionLedger,
	FiberProfileInspectionState,
	FiberProfileConservationAudit,
	FastnessScore,
	DisplayHours,
	DyeFastnessInspectionLedger,
	DyeFastnessInspectionState,
	DyeFastnessConservationAudit,
	SolubilityRisk,
	CleaningAllowed,
	SolubilityInspectionLedger,
	SolubilityInspectionState,
	SolubilityConservationAudit,
	Trend,
	AgingConfidence,
	AgingScoreInspectionLedger,
	AgingScoreInspectionState,
	AgingScoreConservationAudit,
	LightDose,
	ExposureRisk,
	LightExposureInspectionLedger,
	LightExposureInspectionState,
	LightExposureConservationAudit,
	MoistureStress,
	MoistureAllowed,
	MoistureInspectionLedger,
	MoistureInspectionState,
	MoistureConservationAudit,
	ReversibilityScore,
	RequiresDoubleReview,
	ReversibilityInspectionLedger,
	ReversibilityInspectionState,
	ReversibilityConservationAudit,
	RemainingBudget,
	SampleAllowed,
	SampleBudgetInspectionLedger,
	SampleBudgetInspectionState,
	SampleBudgetConservationAudit,
}
