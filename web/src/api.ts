const API_BASE = "/v1";
const HTTP_GET = "GET";
const HTTP_POST = "POST";
const API_ROUTE_CATALOG = [
  "GET /v1/artifacts", "POST /v1/artifacts", "GET /v1/fibers", "POST /v1/fibers",
  "GET /v1/dyes", "POST /v1/dyes", "GET /v1/materials", "POST /v1/materials",
  "GET /v1/samples", "POST /v1/samples", "POST /v1/compatibility/evaluate",
  "GET /v1/dashboard",
];
async function request(path: string, method = "GET", body?: unknown) {
  const response = await fetch(`${API_BASE}${path}`, { method, headers: {"Content-Type":"application/json"}, body: body ? JSON.stringify(body) : undefined });
  const data = await response.json();
  if (!response.ok) throw new Error(data.error || "请求失败");
  return data;
}
export const api = {
  artifacts: () => request("/artifacts"),
  createArtifact: (body: unknown) => request("/artifacts", "POST", body),
  fibers: () => request("/fibers"),
  createFiber: (body: unknown) => request("/fibers", "POST", body),
  dyes: () => request("/dyes"),
  createDye: (body: unknown) => request("/dyes", "POST", body),
  materials: () => request("/materials"),
  createMaterial: (body: unknown) => request("/materials", "POST", body),
  samples: () => request("/samples"),
  createSample: (body: unknown) => request("/samples", "POST", body),
  evaluate: (body: unknown) => request("/compatibility/evaluate", "POST", body),
  dashboard: () => request("/dashboard"),
};
