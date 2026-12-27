package testkit

import (
	"cmp"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// The models that a scripted server of a Kind offers, unless Names says otherwise.
const (
	GoodModel      = "qwen3:8b"
	SearchModel    = "nomic-embed-text:latest"
	OldModel       = "old-chat:latest"
	ElsewhereModel = "huge:cloud"
	LoadedModel    = "qwen/qwen3-8b" // Of LM Studio.
)

var offered = map[string][]string{
	"ollama":    {SearchModel, OldModel, ElsewhereModel, GoodModel},
	"lm_studio": {"text-embedding-nomic", LoadedModel, "mistral/old"},
	"vllm":      {"test-model"},
}

// What Ollama 0.40 answers, shortened. The embedding model's name is that of a real one.
const (
	ollamaTags = `{"models":[
{"name":"nomic-embed-text:latest","model":"nomic-embed-text:latest","modified_at":"2026-11-02T08:00:00.5+01:00","size":274302450,"details":{"format":"gguf","family":"nomic-bert","parameter_size":"137M","quantization_level":"F16","context_length":2048},"capabilities":["embedding"]},
{"name":"old-chat:latest","model":"old-chat:latest","modified_at":"2025-01-01T00:00:00Z","size":3825819519,"details":{"format":"gguf","family":"llama","parameter_size":"7B","quantization_level":"Q4_0"}},
{"name":"huge:cloud","model":"huge:cloud","modified_at":"2026-12-01T00:00:00Z","size":382,"remote_model":"huge","remote_host":"https://ollama.example:443","details":{"family":"huge","parameter_size":"671B"},"capabilities":["completion","tools"]},
{"name":"qwen3:8b","model":"qwen3:8b","modified_at":"2026-12-20T18:59:20Z","size":5200000000,"details":{"format":"gguf","family":"qwen3","parameter_size":"8.2B","quantization_level":"Q4_K_M"}}]}`
	ollamaRunning = `{"models":[{"name":"qwen3:8b","model":"qwen3:8b","size":7100000000,"size_vram":6800000000,"expires_at":"2100-01-01T00:05:00Z","context_length":CONTEXT}]}`
	lmStudio      = `{"models":[
{"type":"embedding","key":"text-embedding-nomic","publisher":"nomic-ai","size_bytes":84000000,"params_string":null,"quantization":{"name":"F16"},"loaded_instances":[],"max_context_length":2048,"format":"gguf"},
{"type":"llm","key":"qwen/qwen3-8b","publisher":"qwen","architecture":"qwen3","size_bytes":5030000000,"params_string":"8B","quantization":{"name":"Q4_K_M","bits_per_weight":4},"loaded_instances":[{"id":"qwen/qwen3-8b","config":{"context_length":8192}}],"max_context_length":40960,"format":"gguf","capabilities":{"vision":false,"trained_for_tool_use":true}},
{"type":"llm","key":"mistral/old","publisher":"mistral","architecture":"mistral","size_bytes":4100000000,"params_string":"7B","quantization":{"name":"Q4_0"},"loaded_instances":[],"max_context_length":32768,"format":"gguf","capabilities":{"vision":true,"trained_for_tool_use":false}}]}`
)

var ollamaShow = map[string]string{
	SearchModel:    `{"capabilities":["embedding"],"model_info":{"general.architecture":"nomic-bert","nomic-bert.context_length":2048}}`,
	OldModel:       `{"capabilities":["completion"],"model_info":{"general.architecture":"llama","llama.context_length":4096},"license":"A very long text"}`,
	ElsewhereModel: `{"capabilities":["completion","tools"],"remote_host":"https://ollama.example:443","model_info":{}}`,
	GoodModel:      `{"capabilities":["completion","tools","thinking"],"model_info":{"general.architecture":"qwen3","general.license":"apache-2.0","general.organization":"Qwen","qwen3.context_length":40960},"serving_context_length":CONTEXT}`,
}

// native answers what only this kind of server knows. It returns false if it has no such page.
func (m *Model) native(w http.ResponseWriter, r *http.Request, body []byte) bool {
	size := strconv.Itoa(cmp.Or(m.askedFor(), m.Context, 16384))
	send := func(text string) bool {
		_, _ = w.Write([]byte(strings.ReplaceAll(text, "CONTEXT", size)))
		return true
	}
	switch m.Kind + " " + r.Method + " " + r.URL.Path {
	case "ollama GET /api/tags":
		return send(ollamaTags)
	case "ollama GET /api/ps":
		if !m.Loaded() {
			return send(`{"models":[]}`)
		}
		return send(ollamaRunning)
	case "ollama POST /api/chat":
		m.chatOllama(w, r, body)
		return true
	case "ollama POST /api/show":
		var ask struct{ Model string }
		text := ""
		if json.Unmarshal(body, &ask) == nil {
			text = ollamaShow[ask.Model]
		}
		return text != "" && send(text)
	case "lm_studio GET /api/v1/models":
		return send(lmStudio)
	}
	return false
}

// Loaded says whether someone used a model since the start. Ollama loads it only then.
func (m *Model) Loaded() bool {
	for _, c := range m.Calls() {
		if strings.HasSuffix(c.Path, "/chat/completions") || c.Path == "/api/chat" {
			return true
		}
	}
	return false
}
