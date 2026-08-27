export type FiberEvidence = {
  tensile_index?: number;
  brittleness?: number;
  moisture_sensitivity?: number;
  ph_min?: number;
  ph_max?: number;
};

export type DyeEvidence = {
  light_fastness?: number;
  wet_fastness?: number;
  migration_risk?: number;
};

export type MaterialEvidence = {
  ph?: number;
  reversible?: boolean;
  bond_strength?: number;
  light_absorption?: number;
};

export type CompatibilityScore = {
  ph: number;
  solubility: number;
  reversibility: number;
  risk: "low" | "medium" | "high";
  messages: string[];
};

function clamp(value: number): number {
  return Math.max(0, Math.min(1, value));
}

function distance(first: number, second: number): number {
  return Math.abs(first - second);
}

export function scorePH(fiber: FiberEvidence, material: MaterialEvidence): number {
  const minimum = Number(fiber.ph_min ?? 5);
  const maximum = Number(fiber.ph_max ?? 7);
  const center = (minimum + maximum) / 2;
  const span = Math.max(0.1, maximum - minimum);
  return clamp(1 - distance(center, Number(material.ph ?? 7)) / (span + 1));
}

export function scoreSolubility(dye: DyeEvidence, material: MaterialEvidence): number {
  const migration = Number(dye.migration_risk ?? 0.5);
  const absorption = Number(material.light_absorption ?? 0.5);
  return clamp(1 - migration * 0.55 - absorption * 0.25);
}

export function scoreReversibility(material: MaterialEvidence): number {
  const reversible = material.reversible ? 0.65 : 0.2;
  const strength = 1 - Number(material.bond_strength ?? 0.5);
  return clamp(reversible + strength * 0.35);
}

export function classifyRisk(ph: number, solubility: number, reversibility: number): "low" | "medium" | "high" {
  if (ph < 0.55 || solubility < 0.55 || reversibility < 0.4) return "high";
  if (ph < 0.75 || solubility < 0.75 || reversibility < 0.65) return "medium";
  return "low";
}

export function evaluateCompatibility(
  fiber: FiberEvidence,
  dye: DyeEvidence,
  material: MaterialEvidence,
): CompatibilityScore {
  const ph = scorePH(fiber, material);
  const solubility = scoreSolubility(dye, material);
  const reversibility = scoreReversibility(material);
  const risk = classifyRisk(ph, solubility, reversibility);
  const messages: string[] = [];
  if (ph < 0.75) messages.push("材料酸碱值接近纤维边界");
  if (solubility < 0.75) messages.push("染料迁移或溶解风险需要复测");
  if (reversibility < 0.65) messages.push("处理方案需要独立复核");
  if (messages.length === 0) messages.push("当前材料组合满足模拟兼容性门槛");
  return { ph, solubility, reversibility, risk, messages };
}

export function displayHours(lightFastness: number, uvProtection: number): number {
  const base = Math.max(4, lightFastness * 14);
  return Math.round(base * clamp(uvProtection) * 10) / 10;
}

export function displayWarning(lightFastness: number, hours: number, uvProtection: number): string {
  const allowed = displayHours(lightFastness, uvProtection);
  if (hours > allowed) return `当前展陈时长超过模拟上限 ${allowed} 小时`;
  if (lightFastness < 3) return "染料耐光等级较低，应采用低照度短时展陈";
  return "展陈环境处于模拟保护范围内";
}

export function sampleRemaining(limit: number, used: number, request: number): number {
  return Math.max(0, limit - used - request);
}

export function sampleDecision(limit: number, used: number, request: number): string {
  const remaining = sampleRemaining(limit, used, request);
  if (request <= 0) return "请输入正的取样质量";
  if (remaining === 0 && used + request > limit) return "超过原件损耗预算";
  if (remaining < limit * 0.2) return "可取样，但需要记录低余量提示";
  return "取样质量在当前预算内";
}

export function stageLabel(stage: string): string {
  const labels: Record<string, string> = {
    draft: "草案",
    review: "待复核",
    approved: "已批准",
    rejected: "已驳回",
  };
  return labels[stage] || "未知阶段";
}

export function riskTone(risk: string): string {
  if (risk === "high") return "risk-high";
  if (risk === "medium") return "risk-medium";
  return "risk-low";
}
