# ADK Go 入门 Demo

这是一个最小的 Google Agent Development Kit（ADK）Go 项目。示例创建一个使用 OpenAI GPT-6.3 Astra 模型的 `llmagent`，并提供一个查询城市本地时间的 Go 函数工具。通过 ADK 的 full launcher，可以用命令行或 Web UI 调试 agent。

## 环境要求

- Go 1.26.12 或更高版本
- OpenAI API Key

## 配置

复制环境变量模板并填入 key：

```bash
cp .env.example .env
# 编辑 .env，填入 OPENAI_API_KEY
```

程序启动时会自动读取项目根目录的 `.env`。也可以直接在当前 shell 中设置环境变量，系统环境变量会作为补充。`.env` 不会被提交到 Git。

如果使用 OpenAI 兼容的代理或第三方服务，可以设置：

```bash
export OPENAI_BASE_URL="https://proxy.example.com/v1"
export OPENAI_API="chat_completions"
```

`OPENAI_BASE_URL` 应填写服务的基础地址，不要附加 `/responses` 或 `/chat/completions`。官方 Responses API 保持 `OPENAI_API` 为空。只有服务提供 `/v1/chat/completions` 而没有 `/v1/responses` 时，才设置为 `chat_completions`。模型名称也需要改成代理服务支持的模型 ID。

## 运行

首次运行会下载 Go 依赖：

```bash
go mod tidy
go run . console
```

在交互界面中可以输入：

```text
What time is it in Tokyo?
```

启动 Web 调试界面：

```bash
go run . web
```

然后打开 <http://localhost:8080>。

查看 launcher 的完整命令帮助：

```bash
go run . --help
```

## 项目结构

```text
.
├── main.go       # 创建模型、agent、launcher 并启动
├── go.mod        # Go 模块和 ADK 依赖
├── go.sum        # 依赖校验和
└── .env.example  # 环境变量模板
```

## 核心流程

1. `openaimodel.NewModel` 创建 GPT-6.3 Astra 模型客户端。
2. `llmagent.New` 将模型、系统指令和本地时间工具组合成 agent。
3. `agent.NewSingleLoader` 把单个 root agent 提供给 launcher。
4. `full.NewLauncher` 根据 `console` 或 `web` 参数启动对应运行方式。

后续可以在 `main.go` 中替换 instruction、增加自定义 Go tool，或拆分成 `agent/` 和 `tools/` 包。
