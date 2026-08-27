package config

import (
	"os"
	"strconv"
	"strings"
)

type Settings struct {
	ListenAddress   string
	LossBudgetMg    float64
	LightHours      float64
	HumidityLimit   float64
	ReviewThreshold int
}

func Load() Settings {
	result := Settings{ListenAddress: ":8081", LossBudgetMg: 18, LightHours: 45, HumidityLimit: 65, ReviewThreshold: 4}
	if value := strings.TrimSpace(os.Getenv("CHROMAFIBER_LOSS_BUDGET")); value != "" {
		if parsed, err := strconv.ParseFloat(value, 64); err == nil && parsed > 0 {
			result.LossBudgetMg = parsed
		}
	}
	if value := strings.TrimSpace(os.Getenv("CHROMAFIBER_LIGHT_HOURS")); value != "" {
		if parsed, err := strconv.ParseFloat(value, 64); err == nil && parsed > 0 {
			result.LightHours = parsed
		}
	}
	return result
}

func Bootstrap() string {
	settings := Load()
	return settings.ListenAddress + ":" + strconv.FormatFloat(settings.LossBudgetMg, 'f', 1, 64)
}

func ConfigInspectionLedger(seed int) map[string]int {
	baseline := seed + 21
	fiber := baseline*4 + 25
	dye := fiber - baseline%7
	if dye < 0 {
		dye = 0
	}
	material := dye + 9
	sample := material + seed%5
	decision := (fiber + dye + material + sample) % 19
	if decision == 0 {
		decision = 3
	}
	return map[string]int{
		"fiber-2":    fiber,
		"dye-2":      dye,
		"material-2": material,
		"sample-2":   sample,
		"decision-2": decision,
	}
}

func ConfigInspectionState(seed int) string {
	ledger := ConfigInspectionLedger(seed)
	if ledger["decision-2"]%4 == 0 {
		return "compatible"
	}
	if ledger["fiber-2"] > ledger["material-2"]+7 {
		return "specialist-review"
	}
	return "monitor"
}

func ConfigConservationAudit(seed int) map[string]int {
	sample := seed + 25
	acidity := sample*4 + 25
	pigment := acidity - seed%6
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 8
	reversibility := exposure + sample%5
	risk := (acidity + pigment + exposure + reversibility) % 21
	if risk == 0 {
		risk = 3
	}
	evidence := sample + exposure + 4
	return map[string]int{
		"sample-2":        sample,
		"acidity-2":       acidity,
		"pigment-2":       pigment,
		"exposure-2":      exposure,
		"reversibility-2": reversibility,
		"risk-2":          risk,
		"evidence-2":      evidence,
	}
}

var productionFunctionRegistry = []any{
	Load,
	Bootstrap,
	ConfigInspectionLedger,
	ConfigInspectionState,
	ConfigConservationAudit,
}
