//! 中美实验室官方接口 + 主要 API 平台：provider × API × 计价快照。
//! 单位：USD/MTok → centi-dollar/MTok（$2.50 → 250）。约 2026-11 公开价，非实时饲料。

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
pub enum SourceKind {
    /// 模型实验室官方 API
    Lab,
    /// 云/聚合 API 平台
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
    // —— 美国实验室官方 ——
    OpenAi,
    Anthropic,
    Google,
    XAi,
    // —— 中国实验室 / 云厂商官方 ——
    DeepSeek,
    DashScope,
    Moonshot,
    Zhipu,
    Volcengine,
    Baidu,
    Tencent,
    MiniMax,
    // —— 主要 API 平台 ——
    OpenRouter,
    AzureOpenAi,
    SiliconFlow,
    Together,
    Fireworks,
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
        }
    }

    pub fn parse(value: &str) -> Option<Self> {
        Some(match value {
            "openai" => Self::OpenAi,
            "anthropic" => Self::Anthropic,
            "google" | "gemini" => Self::Google,
            "xai" | "grok" => Self::XAi,
            "deepseek" | "dsf" | "deepseek-flash" => Self::DeepSeek,
            "dashscope" | "qwen" | "alibaba" | "bailian" | "百炼" => Self::DashScope,
            "moonshot" | "kimi" => Self::Moonshot,
            "zhipu" | "glm" | "bigmodel" => Self::Zhipu,
            "volcengine" | "doubao" | "ark" => Self::Volcengine,
            "baidu" | "ernie" | "qianfan" => Self::Baidu,
            "tencent" | "hunyuan" => Self::Tencent,
            "minimax" => Self::MiniMax,
            "openrouter" => Self::OpenRouter,
            "azure" | "azure-openai" => Self::AzureOpenAi,
            "siliconflow" => Self::SiliconFlow,
            "together" => Self::Together,
            "fireworks" => Self::Fireworks,
            _ => return None,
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
            Self::OpenAi | Self::Anthropic | Self::Google | Self::XAi | Self::AzureOpenAi => {
                Region::Us
            }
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
            // 百炼控制台常见 DASHSCOPE_API_KEY；client 另认 BAILIAN_API_KEY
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
        }
    }
}

/// 兼容旧名。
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
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct ModelRate {
    pub endpoint: Endpoint,
    pub id: &'static str,
    pub api_model: &'static str,
    pub api: ApiKind,
    pub input_cent_per_mtok: u32,
    pub output_cent_per_mtok: u32,
    pub cached_input_cent_per_mtok: Option<u32>,
    pub context_tokens: u32,
}

impl ModelRate {
    pub fn source(self) -> SourceKind {
        self.endpoint.source()
    }

    pub fn region(self) -> Region {
        self.endpoint.region()
    }

    pub fn estimate_input_micro_usd(self, tokens: u32) -> u64 {
        (self.input_cent_per_mtok as u64)
            .saturating_mul(tokens as u64)
            .saturating_mul(10_000)
            / 1_000_000
    }

    pub fn estimate_output_micro_usd(self, tokens: u32) -> u64 {
        (self.output_cent_per_mtok as u64)
            .saturating_mul(tokens as u64)
            .saturating_mul(10_000)
            / 1_000_000
    }

    pub fn estimate_round_micro_usd(self, input_tokens: u32, output_tokens: u32) -> u64 {
        self.estimate_input_micro_usd(input_tokens)
            .saturating_add(self.estimate_output_micro_usd(output_tokens))
    }
}

pub fn estimate_tokens(bytes: usize) -> u32 {
    ((bytes + 3) / 4) as u32
}

pub fn catalog() -> &'static [ModelRate] {
    &CATALOG
}

pub fn find(id: &str) -> Option<&'static ModelRate> {
    catalog()
        .iter()
        .find(|rate| rate.id == id || rate.api_model == id)
}

macro_rules! rate {
    ($ep:ident, $id:expr, $api_model:expr, $api:ident, $in:expr, $out:expr, $cache:expr, $ctx:expr) => {
        ModelRate {
            endpoint: Endpoint::$ep,
            id: $id,
            api_model: $api_model,
            api: ApiKind::$api,
            input_cent_per_mtok: $in,
            output_cent_per_mtok: $out,
            cached_input_cent_per_mtok: $cache,
            context_tokens: $ctx,
        }
    };
}

// 计价单位：USD centi-dollar / MTok（$0.30 → 30）。约 2026-11 快照；DeepSeek 取 peak；百炼取公开 USD 档。
const CATALOG: [ModelRate; 32] = [
    // —— US labs ——
    rate!(OpenAi, "gpt-4o-mini", "gpt-4o-mini", ChatCompletions, 15, 60, Some(8), 128_000),
    rate!(OpenAi, "gpt-4o", "gpt-4o", ChatCompletions, 250, 1_000, Some(125), 128_000),
    rate!(OpenAi, "gpt-5-nano", "gpt-5-nano", ChatCompletions, 5, 40, Some(1), 400_000),
    rate!(Anthropic, "claude-haiku-4-5", "claude-haiku-4-5", AnthropicMessages, 100, 500, Some(10), 200_000),
    rate!(Anthropic, "claude-sonnet-5-5", "claude-sonnet-5-5", AnthropicMessages, 200, 1_000, Some(10), 1_000_000),
    rate!(Anthropic, "claude-opus-5-5", "claude-opus-5-5", AnthropicMessages, 400, 2_000, Some(20), 1_000_000),
    rate!(Google, "gemini-2.5-flash-lite", "gemini-2.5-flash-lite", GeminiGenerate, 10, 40, None, 1_000_000),
    rate!(Google, "gemini-4-argon", "gemini-4-argon", GeminiGenerate, 200, 1_000, Some(10), 1_000_000),
    rate!(XAi, "grok-4", "grok-4", ChatCompletions, 200, 1_000, Some(20), 256_000),
    // —— DeepSeek 官方（api-docs：deepseek-flash / deepseek-v4-pro；旧 chat/reasoner 已退役）——
    rate!(DeepSeek, "deepseek-flash", "deepseek-flash", ChatCompletions, 30, 120, Some(1), 1_000_000),
    rate!(DeepSeek, "deepseek-v4-pro", "deepseek-v4-pro", ChatCompletions, 132, 396, Some(4), 1_000_000),
    // —— 阿里云百炼 / DashScope（compatible-mode；key=DASHSCOPE_API_KEY|BAILIAN_API_KEY）——
    rate!(DashScope, "bailian/qwen3.5-flash", "qwen3.5-flash", ChatCompletions, 10, 40, Some(1), 1_000_000),
    rate!(DashScope, "bailian/qwen3.7-flash", "qwen3.7-flash", ChatCompletions, 3, 13, Some(1), 1_000_000),
    rate!(DashScope, "bailian/qwen-plus", "qwen-plus", ChatCompletions, 40, 120, None, 131_072),
    rate!(DashScope, "bailian/qwen3.7-plus", "qwen3.7-plus", ChatCompletions, 40, 160, Some(8), 1_000_000),
    rate!(DashScope, "bailian/qwen3.8-max", "qwen3.8-max", ChatCompletions, 200, 600, Some(25), 992_000),
    rate!(Moonshot, "kimi-k2.6", "kimi-k2.6", ChatCompletions, 97, 404, Some(16), 262_144),
    rate!(Moonshot, "kimi-k3", "kimi-k3", ChatCompletions, 300, 1_500, Some(30), 1_000_000),
    rate!(Zhipu, "glm-4.7", "glm-4.7", ChatCompletions, 30, 120, Some(6), 200_000),
    rate!(Zhipu, "glm-5.2", "glm-5.2", ChatCompletions, 140, 440, Some(26), 1_000_000),
    rate!(Volcengine, "doubao-seed-2-mini", "doubao-seed-2-0-mini", ChatCompletions, 10, 40, Some(2), 256_000),
    rate!(Volcengine, "doubao-seed-2-pro", "doubao-seed-2-0-pro", ChatCompletions, 50, 300, Some(10), 256_000),
    rate!(Baidu, "ernie-4.5-turbo", "ernie-4.5-turbo", ChatCompletions, 12, 48, Some(3), 128_000),
    rate!(Tencent, "hunyuan-turbos", "hunyuan-turbos", ChatCompletions, 12, 30, None, 256_000),
    rate!(MiniMax, "minimax-m3.1-flash", "MiniMax-M3.1-Flash", ChatCompletions, 15, 60, None, 200_000),
    // —— API platforms ——
    rate!(OpenRouter, "openrouter/auto", "openrouter/auto", ChatCompletions, 20, 80, None, 200_000),
    rate!(SiliconFlow, "sf/deepseek-flash", "deepseek-ai/DeepSeek-V4-Flash", ChatCompletions, 13, 28, None, 1_000_000),
    rate!(Together, "together/kimi-k3", "moonshotai/Kimi-K3", ChatCompletions, 300, 1_500, Some(30), 1_000_000),
    rate!(Fireworks, "fw/glm-5.3-flash", "accounts/fireworks/models/glm-5p3-flash", ChatCompletions, 15, 50, Some(3), 1_000_000),
    rate!(AzureOpenAi, "azure/gpt-4o-mini", "gpt-4o-mini", ChatCompletions, 15, 60, Some(8), 128_000),
    rate!(OpenRouter, "openrouter/claude-sonnet-5.5", "anthropic/claude-sonnet-5.5", ChatCompletions, 200, 1_000, Some(10), 1_000_000),
    // 兼容旧表 id（仍指向现行 api_model）
    rate!(DeepSeek, "deepseek-v4-flash", "deepseek-flash", ChatCompletions, 30, 120, Some(1), 1_000_000),
];

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn covers_us_cn_labs_and_platforms() {
        let labs_us = catalog()
            .iter()
            .filter(|r| r.source() == SourceKind::Lab && r.region() == Region::Us)
            .count();
        let labs_cn = catalog()
            .iter()
            .filter(|r| r.source() == SourceKind::Lab && r.region() == Region::Cn)
            .count();
        let platforms = catalog()
            .iter()
            .filter(|r| r.source() == SourceKind::Platform)
            .count();
        assert!(labs_us >= 5);
        assert!(labs_cn >= 8);
        assert!(platforms >= 5);
    }

    #[test]
    fn endpoints_expose_base_url_and_key_env() {
        assert!(Endpoint::DeepSeek.default_base_url().contains("deepseek"));
        assert_eq!(Endpoint::OpenRouter.api_key_env(), "OPENROUTER_API_KEY");
        assert_eq!(Endpoint::DashScope.source(), SourceKind::Lab);
        assert_eq!(Endpoint::SiliconFlow.source(), SourceKind::Platform);
    }

    #[test]
    fn cn_flash_cheaper_than_us_flagship() {
        let qwen = find("bailian/qwen3.7-flash").unwrap();
        let gpt = find("gpt-4o").unwrap();
        assert!(qwen.estimate_round_micro_usd(1_000, 200) < gpt.estimate_round_micro_usd(1_000, 200));
    }

    #[test]
    fn deepseek_and_bailian_ids_resolve() {
        assert_eq!(Endpoint::parse("dsf"), Some(Endpoint::DeepSeek));
        assert_eq!(Endpoint::parse("bailian"), Some(Endpoint::DashScope));
        let flash = find("deepseek-flash").unwrap();
        assert_eq!(flash.api_model, "deepseek-flash");
        assert_eq!(flash.cached_input_cent_per_mtok, Some(1));
        let plus = find("qwen-plus").unwrap();
        assert_eq!(plus.endpoint, Endpoint::DashScope);
        assert_eq!(find("deepseek-v4-flash").unwrap().api_model, "deepseek-flash");
    }
}
