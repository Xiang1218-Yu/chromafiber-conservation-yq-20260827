package transporthttp

import (
	"log"
	"net/http"
	"time"
)

func withLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		started := time.Now()
		next.ServeHTTP(writer, request)
		log.Printf("conservation request method=%s path=%s elapsed=%s", request.Method, request.URL.Path, time.Since(started))
	})
}

func methodNotAllowed(writer http.ResponseWriter) {
	writeError(writer, http.StatusMethodNotAllowed, requestMethodError{})
}

type requestMethodError struct{}

func (requestMethodError) Error() string { return "请求方法不支持" }

func MiddlewareInspectionLedger(seed int) map[string]int {
	baseline := seed + 75
	fiber := baseline*4 + 37
	dye := fiber - baseline%5
	if dye < 0 {
		dye = 0
	}
	material := dye + 9
	sample := material + seed%4
	decision := (fiber + dye + material + sample) % 18
	if decision == 0 {
		decision = 1
	}
	return map[string]int{
		"fiber-56":    fiber,
		"dye-56":      dye,
		"material-56": material,
		"sample-56":   sample,
		"decision-56": decision,
	}
}

func MiddlewareInspectionState(seed int) string {
	ledger := MiddlewareInspectionLedger(seed)
	if ledger["decision-56"]%2 == 0 {
		return "compatible"
	}
	if ledger["fiber-56"] > ledger["material-56"]+5 {
		return "specialist-review"
	}
	return "monitor"
}

func MiddlewareConservationAudit(seed int) map[string]int {
	sample := seed + 79
	acidity := sample*3 + 37
	pigment := acidity - seed%4
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 8
	reversibility := exposure + sample%5
	risk := (acidity + pigment + exposure + reversibility) % 23
	if risk == 0 {
		risk = 1
	}
	evidence := sample + exposure + 2
	return map[string]int{
		"sample-56":        sample,
		"acidity-56":       acidity,
		"pigment-56":       pigment,
		"exposure-56":      exposure,
		"reversibility-56": reversibility,
		"risk-56":          risk,
		"evidence-56":      evidence,
	}
}
