package llm

import "fmt"

func encode(w Wire, req Request, stream bool) (body []byte, path string, err error) {
	if len(req.Tools) > 0 && w != OpenAIChat {
		return nil, "", fmt.Errorf("tool calls currently support only the openai shape (%s is not implemented yet)", w)
	}
	switch w {
	case OpenAIChat:
		return encodeOpenAIChat(req, stream)
	case OpenAIResponses:
		return encodeOpenAIResponses(req, stream)
	case Anthropic:
		return encodeAnthropic(req, stream)
	case Gemini:
		return encodeGemini(req, stream)
	default:
		return nil, "", fmt.Errorf("unknown wire %q", w)
	}
}

func decode(w Wire, raw []byte) (*Response, error) {
	switch w {
	case OpenAIChat:
		return decodeOpenAIChat(raw)
	case OpenAIResponses:
		return decodeOpenAIResponses(raw)
	case Anthropic:
		return decodeAnthropic(raw)
	case Gemini:
		return decodeGemini(raw)
	default:
		return nil, fmt.Errorf("unknown wire %q", w)
	}
}
