//! Endpoint / region / API 元数据（与价表分离；价在 SQL）。

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
pub enum SourceKind {
    Lab,
    Platform,
}

impl SourceKind {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Lab => "lab",
            Self::Platform => "platform",
        }
    }

    pub fn parse(value: &str) -> Option<Self> {
        match value {
            "lab" | "official" => Some(Self::Lab),
            "platform" | "api" => Some(Self::Platform),
            _ => None,
        }
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
pub enum Region {
    Us,
    Cn,
    Global,
}

impl Region {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Us => "us",
            Self::Cn => "cn",
            Self::Global => "global",
        }
    }

    pub fn parse(value: &str) -> Option<Self> {
        match value {
            "us" | "usa" => Some(Self::Us),
            "cn" | "china" => Some(Self::Cn),
            "global" | "all" => Some(Self::Global),
            _ => None,
        }
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
pub enum Endpoint {
    OpenAi,
    Anthropic,
    Google,
    XAi,
    DeepSeek,
    DashScope,
    Moonshot,
    Zhipu,
    Volcengine,
    Baidu,
    Tencent,
    MiniMax,
    OpenRouter,
    AzureOpenAi,
    SiliconFlow,
    Together,
    Fireworks,
    Mistral,
    Cohere,
    Perplexity,
    AmazonNova,
    Meta,
}

impl Endpoint {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::OpenAi => "openai",
            Self::Anthropic => "anthropic",
            Self::Google => "google",
            Self::XAi => "xai",
            Self::DeepSeek => "deepseek",
            Self::DashScope => "dashscope",
            Self::Moonshot => "moonshot",
            Self::Zhipu => "zhipu",
            Self::Volcengine => "volcengine",
            Self::Baidu => "baidu",
            Self::Tencent => "tencent",
            Self::MiniMax => "minimax",
            Self::OpenRouter => "openrouter",
            Self::AzureOpenAi => "azure",
            Self::SiliconFlow => "siliconflow",
            Self::Together => "together",
            Self::Fireworks => "fireworks",
            Self::Mistral => "mistral",
            Self::Cohere => "cohere",
            Self::Perplexity => "perplexity",
            Self::AmazonNova => "amazon-nova",
            Self::Meta => "meta",
        }
    }

    pub fn parse(value: &str) -> Option<Self> {
        Some(match value {
            "openai" => Self::OpenAi,
            "anthropic" => Self::Anthropic,
            "google" | "gemini" | "google-gemini" => Self::Google,
            "xai" | "grok" => Self::XAi,
            "deepseek" | "dsf" | "deepseek-flash" => Self::DeepSeek,
            "dashscope" | "qwen" | "alibaba" | "alibaba-qwen" | "bailian" | "百炼" => {
                Self::DashScope
            }
            "moonshot" | "kimi" | "moonshot-ai" => Self::Moonshot,
            "zhipu" | "glm" | "bigmodel" | "zhipu-ai" => Self::Zhipu,
            "volcengine" | "doubao" | "ark" => Self::Volcengine,
            "baidu" | "ernie" | "qianfan" => Self::Baidu,
            "tencent" | "hunyuan" => Self::Tencent,
            "minimax" => Self::MiniMax,
            "openrouter" => Self::OpenRouter,
            "azure" | "azure-openai" => Self::AzureOpenAi,
            "siliconflow" => Self::SiliconFlow,
            "together" => Self::Together,
            "fireworks" => Self::Fireworks,
            "mistral" | "mistral-ai" => Self::Mistral,
            "cohere" => Self::Cohere,
            "perplexity" => Self::Perplexity,
            "amazon-nova" | "nova" | "aws" => Self::AmazonNova,
            "meta" => Self::Meta,
            _ => return None,
        })
    }

    /// Map AICostBudget `provider_id` → our Endpoint when known.
    pub fn from_feed_provider(provider_id: &str) -> Option<Self> {
        Self::parse(provider_id).or_else(|| match provider_id {
            "google-gemini" => Some(Self::Google),
            "alibaba-qwen" => Some(Self::DashScope),
            "moonshot-ai" => Some(Self::Moonshot),
            "zhipu-ai" => Some(Self::Zhipu),
            "mistral-ai" => Some(Self::Mistral),
            "amazon-nova" => Some(Self::AmazonNova),
            _ => None,
        })
    }

    pub fn source(self) -> SourceKind {
        match self {
            Self::OpenRouter
            | Self::AzureOpenAi
            | Self::SiliconFlow
            | Self::Together
            | Self::Fireworks => SourceKind::Platform,
            _ => SourceKind::Lab,
        }
    }

    pub fn region(self) -> Region {
        match self {
            Self::OpenAi
            | Self::Anthropic
            | Self::Google
            | Self::XAi
            | Self::AzureOpenAi
            | Self::Mistral
            | Self::Cohere
            | Self::Perplexity
            | Self::AmazonNova
            | Self::Meta => Region::Us,
            Self::DeepSeek
            | Self::DashScope
            | Self::Moonshot
            | Self::Zhipu
            | Self::Volcengine
            | Self::Baidu
            | Self::Tencent
            | Self::MiniMax
            | Self::SiliconFlow => Region::Cn,
            Self::OpenRouter | Self::Together | Self::Fireworks => Region::Global,
        }
    }

    pub fn api_key_env(self) -> &'static str {
        match self {
            Self::OpenAi => "OPENAI_API_KEY",
            Self::Anthropic => "ANTHROPIC_API_KEY",
            Self::Google => "GEMINI_API_KEY",
            Self::XAi => "XAI_API_KEY",
            Self::DeepSeek => "DEEPSEEK_API_KEY",
            Self::DashScope => "DASHSCOPE_API_KEY",
            Self::Moonshot => "MOONSHOT_API_KEY",
            Self::Zhipu => "ZHIPU_API_KEY",
            Self::Volcengine => "ARK_API_KEY",
            Self::Baidu => "QIANFAN_API_KEY",
            Self::Tencent => "HUNYUAN_API_KEY",
            Self::MiniMax => "MINIMAX_API_KEY",
            Self::OpenRouter => "OPENROUTER_API_KEY",
            Self::AzureOpenAi => "AZURE_OPENAI_API_KEY",
            Self::SiliconFlow => "SILICONFLOW_API_KEY",
            Self::Together => "TOGETHER_API_KEY",
            Self::Fireworks => "FIREWORKS_API_KEY",
            Self::Mistral => "MISTRAL_API_KEY",
            Self::Cohere => "COHERE_API_KEY",
            Self::Perplexity => "PERPLEXITY_API_KEY",
            Self::AmazonNova => "AWS_ACCESS_KEY_ID",
            Self::Meta => "META_API_KEY",
        }
    }

    pub fn default_base_url(self) -> &'static str {
        match self {
            Self::OpenAi => "https://api.openai.com/v1",
            Self::Anthropic => "https://api.anthropic.com",
            Self::Google => "https://generativelanguage.googleapis.com/v1beta",
            Self::XAi => "https://api.x.ai/v1",
            Self::DeepSeek => "https://api.deepseek.com",
            Self::DashScope => "https://dashscope.aliyuncs.com/compatible-mode/v1",
            Self::Moonshot => "https://api.moonshot.cn/v1",
            Self::Zhipu => "https://open.bigmodel.cn/api/paas/v4",
            Self::Volcengine => "https://ark.cn-beijing.volces.com/api/v3",
            Self::Baidu => "https://qianfan.baidubce.com/v2",
            Self::Tencent => "https://api.hunyuan.cloud.tencent.com/v1",
            Self::MiniMax => "https://api.minimax.chat/v1",
            Self::OpenRouter => "https://openrouter.ai/api/v1",
            Self::AzureOpenAi => "https://{resource}.openai.azure.com/openai/deployments",
            Self::SiliconFlow => "https://api.siliconflow.cn/v1",
            Self::Together => "https://api.together.xyz/v1",
            Self::Fireworks => "https://api.fireworks.ai/inference/v1",
            Self::Mistral => "https://api.mistral.ai/v1",
            Self::Cohere => "https://api.cohere.com/v2",
            Self::Perplexity => "https://api.perplexity.ai",
            Self::AmazonNova => "https://bedrock-runtime.us-east-1.amazonaws.com",
            Self::Meta => "https://api.meta.ai/v1",
        }
    }
}

pub type Provider = Endpoint;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ApiKind {
    ChatCompletions,
    AnthropicMessages,
    GeminiGenerate,
}

impl ApiKind {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::ChatCompletions => "chat.completions",
            Self::AnthropicMessages => "messages",
            Self::GeminiGenerate => "generateContent",
        }
    }

    pub fn for_endpoint(endpoint: Endpoint) -> Self {
        match endpoint {
            Endpoint::Anthropic => Self::AnthropicMessages,
            Endpoint::Google => Self::GeminiGenerate,
            _ => Self::ChatCompletions,
        }
    }
}
