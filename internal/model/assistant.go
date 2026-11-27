package model

func init() {
	register("ai-endpoints", "AI model endpoint", "system/ai", []string{"global", "site"}, func() Entity { return &AIEndpoint{} })
}

// KindAIEndpoint is a model the assistant may use.
const KindAIEndpoint Kind = "ai_endpoint"

// AIEndpoint is a language model the assistant may send questions to
// (docs/decisions/0034-ai-assistant.md, AI1): an OpenAI-compatible API,
// on the LAN (local) or at a provider (cloud). Endpoints are the only
// places the assistant sends data. One that may train on what it is sent
// is refused.
type AIEndpoint struct {
	_             KindDesc `kind:"name=ai_endpoint,label=AI model endpoint,group=settings,perm=settings.ai_endpoint,ai=none,risk=high" doc:"AIEndpoint is a language model the assistant may send questions to: an OpenAI-compatible API on the LAN (local) or at a provider (cloud). Endpoints are the only places the assistant sends data; one that may train on what it is sent is refused."`
	Meta          `yaml:",inline"`
	Enabled       bool            `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"none" doc:"A disabled endpoint is never asked."`
	URL           string          `json:"url" yaml:"url" validate:"required,url,max=1024" ui:"label=Base URL,order=10,help=The API's base such as http://lab-gpu:8000/v1; Testudo adds /chat/completions" sensitive:"none" perm:"field=general" audit:"diff" ai:"none" format:"url" doc:"The API's base URL; Testudo adds /chat/completions."`
	Model         string          `json:"model" yaml:"model" validate:"required,max=256" ui:"label=Model,order=20,help=The model's name as the API knows it" sensitive:"none" perm:"field=general" audit:"diff" ai:"none" doc:"The model's name as the API knows it."`
	Credential    Ref[Credential] `json:"credential,omitzero" yaml:"credential,omitempty" validate:"-" ui:"label=Key,widget=ref-picker,ref=credential,role=authenticates_with,order=30,help=A bearer credential when the API asks for a key" ref:"role=authenticates_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"none" doc:"A bearer credential when the API asks for a key."`
	Location      string          `json:"location" yaml:"location" validate:"required,oneof=local cloud" ui:"label=Runs,widget=select,order=40,help=local: on your network; it may see personal data a person may see. cloud: at a provider; it never sees personal data or secrets" sensitive:"none" perm:"field=general" audit:"diff" ai:"none" doc:"Where the model runs: local (on your network) or cloud (at a provider). A cloud model never sees personal data or secrets."`
	ModelClass    string          `json:"model_class" yaml:"model_class" validate:"required,oneof=small medium large" ui:"label=Size,widget=select,order=50,help=small: 7 to 14B on a laptop or CPU; medium: 27 to 70B; large: cloud models. Sets how many tools and how much context a turn gets" sensitive:"none" perm:"field=general" audit:"diff" ai:"none" doc:"The model's size class; it sets how many tools and how much context a turn gets."`
	ContextTokens int             `json:"context_tokens,omitempty" yaml:"context_tokens,omitempty" validate:"min=0,max=4000000" ui:"label=Context window,order=60,help=Tokens; empty is the size class's default" sensitive:"none" perm:"field=general" audit:"diff" ai:"none" unit:"count" doc:"The model's context window in tokens; empty is the size class's default."`
	TimeoutSec    int             `json:"timeout_sec,omitempty" yaml:"timeout_sec,omitempty" validate:"min=0,max=600" ui:"label=Timeout,order=70,help=Seconds a turn may take; empty is 60" sensitive:"none" perm:"field=general" audit:"diff" ai:"none" unit:"s" doc:"Seconds one request may take; empty is 60."`
	PriceInput    float64         `json:"price_input,omitempty" yaml:"price_input,omitempty" validate:"min=0,max=1000" ui:"label=Price per million input tokens,group=Cost,order=100" sensitive:"none" perm:"field=cost" audit:"diff" ai:"none" unit:"none" doc:"The price of a million input tokens, in the site's budget currency."`
	PriceOutput   float64         `json:"price_output,omitempty" yaml:"price_output,omitempty" validate:"min=0,max=1000" ui:"label=Price per million output tokens,group=Cost,order=110" sensitive:"none" perm:"field=cost" audit:"diff" ai:"none" unit:"none" doc:"The price of a million output tokens, in the site's budget currency."`
	MayTrain      bool            `json:"may_train,omitempty" yaml:"may_train,omitempty" validate:"-" ui:"label=The provider may train on what it is sent,order=80,help=Such an endpoint is refused" sensitive:"none" perm:"field=general" audit:"diff" ai:"none" doc:"Whether the provider may train on what it is sent; such an endpoint is refused."`
}

func (AIEndpoint) Kind() Kind { return KindAIEndpoint }

// Rules: an endpoint that may train on the data is refused.
func (e *AIEndpoint) Rules() []FieldError {
	if e.MayTrain {
		return []FieldError{{Field: "may_train", Rule: "refused", Message: "an endpoint whose provider may train on what it is sent is refused"}}
	}
	return nil
}
