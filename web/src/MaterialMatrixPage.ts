export const MaterialMatrixPage = {
  title: "材料兼容性矩阵",
  mount(target: HTMLElement, value: unknown) {
    const node = document.createElement("article");
    node.className = "card";
    node.innerHTML = `<h3>材料兼容性矩阵</h3><p class="muted">专业规则、证据版本和状态变化由 Go 服务返回。</p><pre>${JSON.stringify(value, null, 2)}</pre>`;
    target.appendChild(node);
  },
};
