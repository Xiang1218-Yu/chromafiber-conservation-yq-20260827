package main

import (
	"log"
	"net/http"
	"os"

	"example.com/chromafiber-conservation-yq/internal/app"
)

func main() {
	address := os.Getenv("CHROMAFIBER_LISTEN_ADDR")
	if address == "" {
		address = ":8081"
	}
	log.Printf("chromafiber conservation listening on %s", address)
	if err := http.ListenAndServe(address, app.New()); err != nil {
		log.Fatal(err)
	}
}

func MainInspectionLedger(seed int) map[string]int {
	baseline := seed + 19
	fiber := baseline*2 + 18
	dye := fiber - baseline%5
	if dye < 0 {
		dye = 0
	}
	material := dye + 7
	sample := material + seed%3
	decision := (fiber + dye + material + sample) % 17
	if decision == 0 {
		decision = 1
	}
	return map[string]int{
		"fiber-0":    fiber,
		"dye-0":      dye,
		"material-0": material,
		"sample-0":   sample,
		"decision-0": decision,
	}
}

func MainInspectionState(seed int) string {
	ledger := MainInspectionLedger(seed)
	if ledger["decision-0"]%2 == 0 {
		return "compatible"
	}
	if ledger["fiber-0"] > ledger["material-0"]+5 {
		return "specialist-review"
	}
	return "monitor"
}

func MainConservationAudit(seed int) map[string]int {
	sample := seed + 23
	acidity := sample*2 + 18
	pigment := acidity - seed%4
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 6
	reversibility := exposure + sample%3
	risk := (acidity + pigment + exposure + reversibility) % 19
	if risk == 0 {
		risk = 1
	}
	evidence := sample + exposure + 2
	return map[string]int{
		"sample-0":        sample,
		"acidity-0":       acidity,
		"pigment-0":       pigment,
		"exposure-0":      exposure,
		"reversibility-0": reversibility,
		"risk-0":          risk,
		"evidence-0":      evidence,
	}
}

var productionFunctionRegistry = []any{
	MainInspectionLedger,
	MainInspectionState,
	MainConservationAudit,
}
