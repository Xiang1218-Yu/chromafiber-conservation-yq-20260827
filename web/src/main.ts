import { api } from "./api.ts";
import { DashboardView } from "./DashboardView.ts";
import { ArtifactsPage } from "./ArtifactsPage.ts";
import { MaterialMatrixPage } from "./MaterialMatrixPage.ts";
import { SamplingBudgetPage } from "./SamplingBudgetPage.ts";
import { AgingTimelinePage } from "./AgingTimelinePage.ts";
import { TreatmentReviewPage } from "./TreatmentReviewPage.ts";
import { DisplayPolicyPage } from "./DisplayPolicyPage.ts";

const root = document.querySelector<HTMLDivElement>("#app")!;
let state: Record<string, any> = { artifacts: [], fibers: [], materials: [], samples: [], dashboard: {} };
function render(message = "") {
  root.innerHTML = `<div class="shell"><header class="hero"><div><div class="eyebrow">TEXTILE CONSERVATION / MATERIAL SCIENCE</div><h1 class="title">染织文物材料兼容性评估台</h1><p class="muted">把纤维、染料、取样、老化和修复材料证据串成可复核的保护决策。</p></div><button class="primary" id="reload">重新读取</button></header><section class="grid"><div class="card"><span class="muted">文物</span><div class="metric">${state.artifacts.length}</div></div><div class="card"><span class="muted">纤维</span><div class="metric">${state.fibers.length}</div></div><div class="card"><span class="muted">材料</span><div class="metric">${state.materials.length}</div></div><div class="card"><span class="muted">取样</span><div class="metric">${state.samples.length}</div></div></section><div class="columns"><section class="panel" id="workbench"></section><section class="panel" id="evidence"></section></div>${message ? `<div class="toast">${message}</div>` : ""}</div>`;
  document.querySelector("#reload")?.addEventListener("click", load);
  const workbench = document.querySelector("#workbench")!;
  DashboardView.mount(workbench, state.dashboard);
  ArtifactsPage.mount(workbench, state.artifacts);
  MaterialMatrixPage.mount(workbench, { materials: state.materials, evaluate: evaluate });
  SamplingBudgetPage.mount(workbench, state.samples);
  AgingTimelinePage.mount(workbench, state.aging || []);
  TreatmentReviewPage.mount(workbench, state.treatments || []);
  DisplayPolicyPage.mount(workbench, state.display || {});
  const evidence = document.querySelector("#evidence")!;
  for (const event of state.events || []) { const item = document.createElement("div"); item.className = "event"; item.textContent = `${event.kind} · ${event.detail}`; evidence.appendChild(item); }
}
async function load() {
  render("正在从 Go API 读取文物状态...");
  try {
    const [artifacts, fibers, dyes, materials, samples, dashboard] = await Promise.all([api.artifacts(), api.fibers(), api.dyes(), api.materials(), api.samples(), api.dashboard()]);
    state = { ...state, artifacts, fibers, dyes, materials, samples, dashboard };
    render();
  } catch (error) { render(error instanceof Error ? error.message : "加载失败"); }
}
async function createArtifact() {
  await api.createArtifact({ title: "新增织锦片段", period: "清末", fiber_type: "丝", conservation_grade: "二级", loss_budget_mg: 15 });
  await load();
}
async function evaluate() {
  const artifact = state.artifacts[0], fiber = state.fibers[0], material = state.materials[0];
  if (artifact && fiber && material) { await api.evaluate({ artifact_id: artifact.id, fiber_id: fiber.id, material_id: material.id }); await load(); }
}
render("准备建立保护评估链路...");
load();
