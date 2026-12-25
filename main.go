package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/cmd/launcher"
	"google.golang.org/adk/v2/cmd/launcher/full"
	adkmodel "google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/model/openaimodel"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/functiontool"
)

func main() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Fatalf("failed to load .env: %v", err)
	}

	ctx := context.Background()

	api := openaimodel.APIResponses
	if strings.EqualFold(os.Getenv("OPENAI_API"), "chat_completions") {
		api = openaimodel.APIChatCompletions
	}
	apiKey := strings.TrimSpace(os.Getenv("OPENAI_API_KEY"))
	if apiKey == "" {
		log.Fatal("OPENAI_API_KEY is not set")
	}

	model, err := openaimodel.NewModel(ctx, "gpt-6.3-astra", &openaimodel.ClientConfig{
		APIKey:     apiKey,
		BaseURL:    os.Getenv("OPENAI_BASE_URL"),
		API:        api,
		HTTPClient: &http.Client{Timeout: 60 * time.Second},
	})
	if err != nil {
		log.Fatalf("failed to create model: %v", err)
	}

	type timeInput struct {
		City string `json:"city"`
	}
	type timeOutput struct {
		City      string `json:"city"`
		LocalTime string `json:"local_time"`
		Timezone  string `json:"timezone"`
	}
	timeTool, err := functiontool.New(functiontool.Config{
		Name:        "get_current_time",
		Description: "Returns the current local time for a city. Use an IANA timezone such as Asia/Tokyo or America/New_York when possible.",
	}, func(ctx agent.Context, input timeInput) (timeOutput, error) {
		city := strings.TrimSpace(input.City)
		timezone := map[string]string{
			"tokyo": "Asia/Tokyo", "东京": "Asia/Tokyo",
			"beijing": "Asia/Shanghai", "北京": "Asia/Shanghai",
			"shanghai": "Asia/Shanghai", "上海": "Asia/Shanghai",
			"suzhou": "Asia/Shanghai", "苏州": "Asia/Shanghai",
			"nanjing": "Asia/Shanghai", "南京": "Asia/Shanghai",
			"wuxi": "Asia/Shanghai", "无锡": "Asia/Shanghai",
			"changzhou": "Asia/Shanghai", "常州": "Asia/Shanghai",
			"xuzhou": "Asia/Shanghai", "徐州": "Asia/Shanghai",
			"new york": "America/New_York", "纽约": "America/New_York",
			"london": "Europe/London", "伦敦": "Europe/London",
		}[strings.ToLower(city)]
		if timezone == "" {
			timezone = city
		}
		location, err := time.LoadLocation(timezone)
		if err != nil {
			return timeOutput{}, err
		}
		return timeOutput{City: city, LocalTime: time.Now().In(location).Format(time.RFC3339), Timezone: timezone}, nil
	})
	if err != nil {
		log.Fatalf("failed to create time tool: %v", err)
	}

	timeAgent, err := llmagent.New(llmagent.Config{
		Name:        "hello_time_agent",
		Model:       model,
		Description: "Tells the current time in a specified city.",
		Instruction: "You are a helpful assistant that tells the current time in a city. Always use get_current_time for time queries. If the city is missing, ask the user to provide one.",
		BeforeModelCallbacks: []llmagent.BeforeModelCallback{
			func(ctx agent.Context, req *adkmodel.LLMRequest) (*adkmodel.LLMResponse, error) {
				log.Printf("sending request to model")
				return nil, nil
			},
		},
		BeforeToolCallbacks: []llmagent.BeforeToolCallback{
			func(ctx agent.Context, t tool.Tool, args map[string]any) (map[string]any, error) {
				log.Printf("calling tool %s with args=%v", t.Name(), args)
				return nil, nil
			},
		},
		AfterToolCallbacks: []llmagent.AfterToolCallback{
			func(ctx agent.Context, t tool.Tool, args, result map[string]any, toolErr error) (map[string]any, error) {
				log.Printf("tool %s result=%v error=%v", t.Name(), result, toolErr)
				return nil, nil
			},
		},
		OnModelErrorCallbacks: []llmagent.OnModelErrorCallback{
			func(ctx agent.Context, req *adkmodel.LLMRequest, modelErr error) (*adkmodel.LLMResponse, error) {
				log.Printf("model request failed: %v", modelErr)
				return nil, nil
			},
		},
		Tools: []tool.Tool{
			timeTool,
		},
	})
	if err != nil {
		log.Fatalf("failed to create agent: %v", err)
	}

	config := &launcher.Config{
		AgentLoader: agent.NewSingleLoader(timeAgent),
	}

	launcher := full.NewLauncher()
	if err := launcher.Execute(ctx, config, os.Args[1:]); err != nil {
		log.Fatalf("run failed: %v\n\n%s", err, launcher.CommandLineSyntax())
	}
}
