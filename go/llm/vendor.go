package llm

type Wire string

const (
	OpenAIChat      Wire = "openai-chat"
	OpenAIResponses Wire = "openai-responses"
	Anthropic       Wire = "anthropic"
	Gemini          Wire = "gemini"
)

type authKind string

const (
	authBearer    authKind = "bearer"
	authAnthropic authKind = "anthropic"
	authGoogle    authKind = "google"
)

type Vendor struct {
	BaseURL string
	Wire    Wire
	Auth    authKind
	Env     string
}

var Vendors = map[string]Vendor{
	"openai":     {"https://api.openai.com/v1", OpenAIChat, authBearer, "OPENAI_API_KEY"},
	"anthropic":  {"https://api.anthropic.com/v1", Anthropic, authAnthropic, "ANTHROPIC_API_KEY"},
	"gemini":     {"https://generativelanguage.googleapis.com/v1beta", Gemini, authGoogle, "GEMINI_API_KEY"},
	"openrouter": {"https://openrouter.ai/api/v1", OpenAIChat, authBearer, "OPENROUTER_API_KEY"},
	"deepseek":   {"https://api.deepseek.com/v1", OpenAIChat, authBearer, "DEEPSEEK_API_KEY"},
	"moonshot":   {"https://api.moonshot.cn/v1", OpenAIChat, authBearer, "MOONSHOT_API_KEY"},
	"kimi":       {"https://api.moonshot.cn/v1", OpenAIChat, authBearer, "MOONSHOT_API_KEY"},
	"qwen":       {"https://dashscope.aliyuncs.com/compatible-mode/v1", OpenAIChat, authBearer, "DASHSCOPE_API_KEY"},
}
