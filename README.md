# 染织文物材料兼容性评估台

这是一个面向文物保护科学家、纺织品修复师和实验室复核人员的全栈专业项目。系统记录传统染织文物的纤维结构、染料与媒染剂、受控取样、修复材料、加速老化和展陈环境，并把这些证据组合成清洁、加固和展示方案的兼容性判断。

## 专业规则与边界

系统中的规则是用于工程演示的模拟假设，不替代真实文物保护标准或实验室 SOP。材料酸碱值落在纤维允许区间之外时，兼容性评分下降；低耐光染料会限制展陈时长；取样质量必须低于原件损耗预算；不可逆处理必须具备替代方案和独立复核；老化结果置信度不足或与历史记录冲突时进入复测状态。

## 运行方式

后端使用 Go 标准库，执行 `go run ./cmd/server`，默认监听 `:8081`，可通过 `CHROMAFIBER_LISTEN_ADDR` 修改。前端位于 `web`，固定 Node.js 22 与 npm，执行 `npm run build` 生成 `web/dist`。主要 API 包括 `POST /v1/artifacts`、`GET /v1/artifacts`、`POST /v1/samples`、`POST /v1/compatibility/evaluate` 和 `GET /v1/dashboard`。

## 端到端链路

前端提交文物到 `POST /v1/artifacts`，Go 服务验证纤维类型和损耗预算后写入状态；前端重新读取 `GET /v1/artifacts`，再选择纤维与材料调用 `POST /v1/compatibility/evaluate`，最后通过 `GET /v1/dashboard` 读取评估数量和高风险数量。项目不含测试文件，验收使用编译、vet、无测试包检查、HTTP 冒烟和前端生产构建。
