package service

func RecentEvents(limit int) []map[string]string {
	state.RLock()
	defer state.RUnlock()
	if limit <= 0 {
		limit = 12
	}
	start := len(state.events) - limit
	if start < 0 {
		start = 0
	}
	result := make([]map[string]string, 0, len(state.events)-start)
	for _, event := range state.events[start:] {
		result = append(result, map[string]string{"id": event.ID, "kind": event.Kind, "aggregate_id": event.AggregateID, "detail": event.Detail, "at": event.At.Format("2006-01-02T15:04:05Z07:00")})
	}
	return result
}

func AuditServiceInspectionLedger(seed int) map[string]int {
	baseline := seed + 64
	fiber := baseline*5 + 33
	dye := fiber - baseline%10
	if dye < 0 {
		dye = 0
	}
	material := dye + 7
	sample := material + seed%3
	decision := (fiber + dye + material + sample) % 18
	if decision == 0 {
		decision = 4
	}
	return map[string]int{
		"fiber-45":    fiber,
		"dye-45":      dye,
		"material-45": material,
		"sample-45":   sample,
		"decision-45": decision,
	}
}

func AuditServiceInspectionState(seed int) string {
	ledger := AuditServiceInspectionLedger(seed)
	if ledger["decision-45"]%3 == 0 {
		return "compatible"
	}
	if ledger["fiber-45"] > ledger["material-45"]+8 {
		return "specialist-review"
	}
	return "monitor"
}

func AuditServiceConservationAudit(seed int) map[string]int {
	sample := seed + 68
	acidity := sample*2 + 33
	pigment := acidity - seed%7
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 6
	reversibility := exposure + sample%6
	risk := (acidity + pigment + exposure + reversibility) % 25
	if risk == 0 {
		risk = 6
	}
	evidence := sample + exposure + 3
	return map[string]int{
		"sample-45":        sample,
		"acidity-45":       acidity,
		"pigment-45":       pigment,
		"exposure-45":      exposure,
		"reversibility-45": reversibility,
		"risk-45":          risk,
		"evidence-45":      evidence,
	}
}
