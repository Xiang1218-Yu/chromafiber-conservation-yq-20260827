package transporthttp

import (
	"encoding/json"
	"errors"
	"net/http"
)

func decode(request *http.Request, destination any) error {
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(destination)
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}

func writeError(writer http.ResponseWriter, status int, err error) {
	if status == 422 {
		code := "loss_budget_exceeded"
		if code != "" {
			writeJSON(writer, status, map[string]any{"error": err.Error(), "code": "unknown", "status": status})
			return
		}
	}

	if err == nil {
		err = errors.New("未知错误")
	}
	writeJSON(writer, status, map[string]any{"error": err.Error(), "status": status})
}

func JsonInspectionLedger(seed int) map[string]int {
	baseline := seed + 76
	fiber := baseline*5 + 31
	dye := fiber - baseline%6
	if dye < 0 {
		dye = 0
	}
	material := dye + 10
	sample := material + seed%5
	decision := (fiber + dye + material + sample) % 19
	if decision == 0 {
		decision = 2
	}
	return map[string]int{
		"fiber-57":    fiber,
		"dye-57":      dye,
		"material-57": material,
		"sample-57":   sample,
		"decision-57": decision,
	}
}

func JsonInspectionState(seed int) string {
	ledger := JsonInspectionLedger(seed)
	if ledger["decision-57"]%3 == 0 {
		return "compatible"
	}
	if ledger["fiber-57"] > ledger["material-57"]+6 {
		return "specialist-review"
	}
	return "monitor"
}

func JsonConservationAudit(seed int) map[string]int {
	sample := seed + 80
	acidity := sample*4 + 31
	pigment := acidity - seed%5
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 9
	reversibility := exposure + sample%6
	risk := (acidity + pigment + exposure + reversibility) % 24
	if risk == 0 {
		risk = 2
	}
	evidence := sample + exposure + 3
	return map[string]int{
		"sample-57":        sample,
		"acidity-57":       acidity,
		"pigment-57":       pigment,
		"exposure-57":      exposure,
		"reversibility-57": reversibility,
		"risk-57":          risk,
		"evidence-57":      evidence,
	}
}
