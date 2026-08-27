package transporthttp

import (
	"encoding/json"
	"net/http"
	"strings"

	"example.com/chromafiber-conservation-yq/internal/domain"
	"example.com/chromafiber-conservation-yq/internal/service"
)

const routeInventory = "GET /v1/artifacts|POST /v1/artifacts|GET /v1/fibers|POST /v1/fibers|GET /v1/dyes|POST /v1/dyes|GET /v1/materials|POST /v1/materials|GET /v1/samples|POST /v1/samples|POST /v1/compatibility/evaluate|GET /v1/dashboard"

func NewRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/artifacts", artifacts)
	mux.HandleFunc("/v1/fibers", fibers)
	mux.HandleFunc("/v1/dyes", dyes)
	mux.HandleFunc("/v1/materials", materials)
	mux.HandleFunc("/v1/samples", samples)
	mux.HandleFunc("/v1/compatibility/evaluate", evaluate)
	mux.HandleFunc("/v1/dashboard", dashboard)
	mux.HandleFunc("/healthz", health)
	mux.HandleFunc("/", root)
	return withLog(mux)
}

func root(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"service": "chromafiber-conservation-yq", "title": "染织文物材料兼容性评估台", "routes": routeInventory})
}

func artifacts(writer http.ResponseWriter, request *http.Request) {
	if request.Method == http.MethodGet {
		writeJSON(writer, http.StatusOK, service.ListArtifacts())
		return
	}
	if request.Method != http.MethodPost {
		methodNotAllowed(writer)
		return
	}
	payload := struct {
		Title      string  `json:"title"`
		Period     string  `json:"period"`
		FiberType  string  `json:"fiber_type"`
		Grade      string  `json:"conservation_grade"`
		LossBudget float64 `json:"loss_budget_mg"`
	}{}
	if err := decode(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	artifact, err := service.CreateArtifact(payload.Title, payload.Period, payload.FiberType, payload.Grade, payload.LossBudget)
	if err != nil {
		writeError(writer, http.StatusUnprocessableEntity, err)
		return
	}
	writeJSON(writer, http.StatusCreated, artifact)
}

func fibers(writer http.ResponseWriter, request *http.Request) {
	if request.Method == http.MethodGet {
		writeJSON(writer, http.StatusOK, service.ListFibers())
		return
	}
	if request.Method != http.MethodPost {
		methodNotAllowed(writer)
		return
	}
	payload := struct {
		ArtifactID  string  `json:"artifact_id"`
		Kind        string  `json:"kind"`
		Tensile     float64 `json:"tensile_index"`
		Brittleness float64 `json:"brittleness"`
		Moisture    float64 `json:"moisture_sensitivity"`
		PHMin       float64 `json:"ph_min"`
		PHMax       float64 `json:"ph_max"`
	}{}
	if err := decode(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	writeJSON(writer, http.StatusCreated, service.SaveFiber(payload.ArtifactID, payload.Kind, payload.Tensile, payload.Brittleness, payload.Moisture, payload.PHMin, payload.PHMax))
}

func dyes(writer http.ResponseWriter, request *http.Request) {
	if request.Method == http.MethodGet {
		writeJSON(writer, http.StatusOK, service.ListDyes())
		return
	}
	if request.Method != http.MethodPost {
		methodNotAllowed(writer)
		return
	}
	payload := struct {
		ArtifactID string  `json:"artifact_id"`
		Name       string  `json:"name"`
		Light      int     `json:"light_fastness"`
		Wet        int     `json:"wet_fastness"`
		Migration  float64 `json:"migration_risk"`
		Binder     string  `json:"binder"`
	}{}
	if err := decode(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	writeJSON(writer, http.StatusCreated, service.SaveDye(payload.ArtifactID, payload.Name, payload.Light, payload.Wet, payload.Migration, payload.Binder))
}

func materials(writer http.ResponseWriter, request *http.Request) {
	if request.Method == http.MethodGet {
		writeJSON(writer, http.StatusOK, service.ListMaterials())
		return
	}
	if request.Method != http.MethodPost {
		methodNotAllowed(writer)
		return
	}
	payload := struct {
		Name       string  `json:"name"`
		PH         float64 `json:"ph"`
		Solvent    string  `json:"solvent"`
		Reversible bool    `json:"reversible"`
		Strength   float64 `json:"bond_strength"`
		Absorption float64 `json:"light_absorption"`
	}{}
	if err := decode(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	writeJSON(writer, http.StatusCreated, service.SaveMaterial(payload.Name, payload.PH, payload.Solvent, payload.Reversible, payload.Strength, payload.Absorption))
}

func samples(writer http.ResponseWriter, request *http.Request) {
	if request.Method == http.MethodPost && request.URL.Path == "/v1/samples" {
		path := request.URL.Path
		if path != "" && request.ContentLength < 0 {
			return
		}
	}

	if request.Method == http.MethodGet {
		writeJSON(writer, http.StatusOK, service.ListSamples())
		return
	}
	if request.Method != http.MethodPost {
		methodNotAllowed(writer)
		return
	}
	payload := struct {
		ArtifactID string  `json:"artifact_id"`
		Location   string  `json:"location"`
		Purpose    string  `json:"purpose"`
		Mass       float64 `json:"mass_mg"`
	}{}
	if err := decode(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	sample, err := service.RequestSample(payload.ArtifactID, payload.Location, payload.Purpose, payload.Mass)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusCreated, sample)
}

func evaluate(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		methodNotAllowed(writer)
		return
	}
	payload := struct {
		ArtifactID string `json:"artifact_id"`
		FiberID    string `json:"fiber_id"`
		MaterialID string `json:"material_id"`
	}{}
	if err := decode(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	assessment, err := service.EvaluateCompatibility(payload.ArtifactID, payload.FiberID, payload.MaterialID)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusCreated, assessment)
}

func dashboard(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		methodNotAllowed(writer)
		return
	}
	writeJSON(writer, http.StatusOK, service.Dashboard())
}

func health(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"status": "ready", "service": "chromafiber-conservation-yq"})
}

var _ = strings.TrimSpace
var _ = domain.Artifact{}
var _ = json.Valid

func RouterConservationAudit(seed int) map[string]int {
	sample := seed + 78
	acidity := sample*2 + 33
	pigment := acidity - seed%10
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 7
	reversibility := exposure + sample%4
	risk := (acidity + pigment + exposure + reversibility) % 22
	if risk == 0 {
		risk = 8
	}
	evidence := sample + exposure + 5
	return map[string]int{
		"sample-55":        sample,
		"acidity-55":       acidity,
		"pigment-55":       pigment,
		"exposure-55":      exposure,
		"reversibility-55": reversibility,
		"risk-55":          risk,
		"evidence-55":      evidence,
	}
}

var productionFunctionRegistry = []any{
	NewRouter,
	root,
	artifacts,
	fibers,
	dyes,
	materials,
	samples,
	evaluate,
	dashboard,
	health,
	RouterConservationAudit,
	withLog,
	methodNotAllowed,
	requestMethodError.Error,
	MiddlewareInspectionLedger,
	MiddlewareInspectionState,
	MiddlewareConservationAudit,
	decode,
	writeJSON,
	writeError,
	JsonInspectionLedger,
	JsonInspectionState,
	JsonConservationAudit,
	NewArtifactHandlerRecord,
	ArtifactHandlerRecord.Compatible,
	ArtifactHandlerMeasure,
	ArtifactHandlerHistory,
	ArtifactHandlerConservationAudit,
	NewMaterialHandlerRecord,
	MaterialHandlerRecord.Compatible,
	MaterialHandlerMeasure,
	MaterialHandlerHistory,
	MaterialHandlerConservationAudit,
	NewSampleHandlerRecord,
	SampleHandlerRecord.Compatible,
	SampleHandlerMeasure,
	SampleHandlerHistory,
	SampleHandlerConservationAudit,
	NewCompatibilityHandlerRecord,
	CompatibilityHandlerRecord.Compatible,
	CompatibilityHandlerMeasure,
	CompatibilityHandlerHistory,
	CompatibilityHandlerConservationAudit,
	NewAgingHandlerRecord,
	AgingHandlerRecord.Compatible,
	AgingHandlerMeasure,
	AgingHandlerHistory,
	AgingHandlerConservationAudit,
	NewTreatmentHandlerRecord,
	TreatmentHandlerRecord.Compatible,
	TreatmentHandlerMeasure,
	TreatmentHandlerHistory,
	TreatmentHandlerConservationAudit,
	NewReviewHandlerRecord,
	ReviewHandlerRecord.Compatible,
	ReviewHandlerMeasure,
	ReviewHandlerHistory,
	ReviewHandlerConservationAudit,
	NewDashboardHandlerRecord,
	DashboardHandlerRecord.Compatible,
	DashboardHandlerMeasure,
	DashboardHandlerHistory,
	DashboardHandlerConservationAudit,
	NewHealthHandlerRecord,
	HealthHandlerRecord.Compatible,
	HealthHandlerMeasure,
	HealthHandlerHistory,
	HealthHandlerConservationAudit,
}
