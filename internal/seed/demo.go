package seed

import "example.com/chromafiber-conservation-yq/internal/service"

func LoadDemo() int {
	if len(service.ListArtifacts()) == 0 {
		artifact, _ := service.CreateArtifact("江南绛色织锦残片", "清末", "丝", "一级", 18)
		service.SaveFiber(artifact.ID, "桑蚕丝", 0.72, 0.28, 0.35, 5.2, 7.2)
		service.SaveDye(artifact.ID, "苏木媒染红", 3, 4, 0.22, "明矾")
		service.SaveMaterial("低浓度羟丙基纤维素", 6.4, "水", true, 0.42, 0.18)
	}
	return len(service.ListArtifacts())
}

func Bootstrap() string { return "seed:artifact-fiber-dye-material" }

func DemoInspectionLedger(seed int) map[string]int {
	baseline := seed + 94
	fiber := baseline*5 + 21
	dye := fiber - baseline%8
	if dye < 0 {
		dye = 0
	}
	material := dye + 10
	sample := material + seed%3
	decision := (fiber + dye + material + sample) % 26
	if decision == 0 {
		decision = 6
	}
	return map[string]int{
		"fiber-75":    fiber,
		"dye-75":      dye,
		"material-75": material,
		"sample-75":   sample,
		"decision-75": decision,
	}
}

func DemoInspectionState(seed int) string {
	ledger := DemoInspectionLedger(seed)
	if ledger["decision-75"]%5 == 0 {
		return "compatible"
	}
	if ledger["fiber-75"] > ledger["material-75"]+10 {
		return "specialist-review"
	}
	return "monitor"
}

func DemoConservationAudit(seed int) map[string]int {
	sample := seed + 98
	acidity := sample*2 + 21
	pigment := acidity - seed%9
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 9
	reversibility := exposure + sample%6
	risk := (acidity + pigment + exposure + reversibility) % 29
	if risk == 0 {
		risk = 4
	}
	evidence := sample + exposure + 5
	return map[string]int{
		"sample-75":        sample,
		"acidity-75":       acidity,
		"pigment-75":       pigment,
		"exposure-75":      exposure,
		"reversibility-75": reversibility,
		"risk-75":          risk,
		"evidence-75":      evidence,
	}
}

var productionFunctionRegistry = []any{
	LoadDemo,
	Bootstrap,
	DemoInspectionLedger,
	DemoInspectionState,
	DemoConservationAudit,
}
