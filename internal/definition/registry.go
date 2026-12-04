package definition

import "fmt"

func Builtins() map[string]Tool {
	return map[string]Tool{
		"gh": {
			Name:  "gh",
			Route: RouteProxy,
			Placeholder: Placeholder{Env: map[string]string{
				"GH_TOKEN": "ghp_lyrebird_placeholder_000000000000000000000000000000",
			}},
			Bindings: []Binding{
				{
					Host:       "api.github.com",
					Kind:       BindingHeader,
					Credential: "github_token",
					HeaderName: "Authorization",
					Template:   "token {{secret}}",
				},
				{
					Host:          "github.com",
					Kind:          BindingBasic,
					Credential:    "github_token",
					BasicUsername: "x-access-token",
					BasicPassword: "{{secret}}",
				},
			},
		},
		"anthropic": {
			Name:  "anthropic",
			Route: RouteProxy,
			Placeholder: Placeholder{Env: map[string]string{
				"ANTHROPIC_API_KEY": "lyrebird_placeholder_anthropic",
			}},
			Bindings: []Binding{
				{
					Host:       "api.anthropic.com",
					Kind:       BindingHeader,
					Credential: "anthropic_api_key",
					HeaderName: "x-api-key",
					Template:   "{{secret}}",
				},
			},
		},
		"datadog": {
			Name:  "datadog",
			Route: RouteProxy,
			Placeholder: Placeholder{Env: map[string]string{
				"DD_API_KEY": "lyrebird_placeholder_dd_api",
				"DD_APP_KEY": "lyrebird_placeholder_dd_app",
			}},
			Bindings: []Binding{
				{
					Host:       "api.datadoghq.com",
					Kind:       BindingHeader,
					Credential: "datadog_api_key",
					HeaderName: "DD-API-KEY",
					Template:   "{{secret}}",
				},
				{
					Host:       "api.datadoghq.com",
					Kind:       BindingHeader,
					Credential: "datadog_app_key",
					HeaderName: "DD-APPLICATION-KEY",
					Template:   "{{secret}}",
				},
			},
		},
		"aws": {
			Name:  "aws",
			Route: RouteProxy,
			Placeholder: Placeholder{Env: map[string]string{
				"AWS_ACCESS_KEY_ID":     "LYREBIRDPLACEHOLDER",
				"AWS_SECRET_ACCESS_KEY": "lyrebird-placeholder-secret",
			}},
			Bindings: []Binding{
				{
					Host:       "s3.amazonaws.com",
					Kind:       BindingAWSSigV4,
					Credential: "aws_default",
					AWSService: "s3",
					AWSRegion:  "us-east-1",
				},
			},
		},
		"gcloud": {
			Name:  "gcloud",
			Route: RouteProxy,
			Placeholder: Placeholder{Env: map[string]string{
				"CLOUDSDK_AUTH_ACCESS_TOKEN": "ya29.lyrebird.placeholder",
			}},
			Bindings: []Binding{
				{
					Host:             "oauth2.googleapis.com",
					Kind:             BindingOAuthToken,
					Credential:       "google_access_token",
					TokenPath:        "/token",
					PlaceholderToken: "ya29.lyrebird.placeholder",
				},
				{
					Host:        "*.googleapis.com",
					Kind:        BindingHeader,
					Credential:  "google_access_token",
					HeaderName:  "Authorization",
					Template:    "Bearer {{secret}}",
					AccessToken: "ya29.lyrebird.placeholder",
				},
			},
		},
		"grpcdemo": {
			Name:  "grpcdemo",
			Route: RouteProxy,
			Placeholder: Placeholder{Env: map[string]string{
				"GRPC_AUTH_TOKEN": "lyrebird-placeholder-grpc",
			}},
			Bindings: []Binding{
				{
					Host:       "grpc.lyrebird.test",
					Kind:       BindingHeader,
					Credential: "grpc_token",
					HeaderName: "Authorization",
					Template:   "Bearer {{secret}}",
				},
			},
		},
		"psql": {
			Name:  "psql",
			Route: RouteExec,
			Exec: &Exec{
				AllowedCommands: []string{"psql", "psql-fixture"},
			},
		},
	}
}

func MustGet(name string) Tool {
	tool, ok := Builtins()[name]
	if !ok {
		panic(fmt.Sprintf("unknown built-in tool %q", name))
	}
	return tool
}
