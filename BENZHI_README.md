# chromafiber-conservation-yq-20260827

基于 Go 实现的染织文物材料兼容性评估台 Web 项目，一款Web 应用，这是一个面向文物保护科学家、纺织品修复师和实验室复核人员的全栈专业项目，系统记录传统染织文物的纤维结构、染料与媒染剂、受控取样、修复材料、加速老化和展陈环境，并把这些证据组合成清洁、加固和展示方案的兼容性判断。

项目源代码、依赖描述和评测专用 Docker 文件共同构成自包含任务；不依赖本机预编译二进制。

## 标准构建、运行和测试命令

```bash
go build ./...
go run ./cmd/server
go test ./...
```

## 前端标准命令

```bash
cd web
npm install
npm run build
```
## 评测容器

评测专用 Dockerfile 为 `benzhi.Dockerfile`，构建脚本为 `build_benzhi_docker.sh`。

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh my-go-task linux/arm64
./build_benzhi_docker.sh my-go-task linux/amd64
docker run -it my-go-task:latest
```
