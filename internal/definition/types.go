package definition

type Route string

const (
	RouteProxy Route = "proxy"
	RouteExec  Route = "exec"
)

type BindingKind string

const (
	BindingHeader     BindingKind = "header"
	BindingBasic      BindingKind = "basic"
	BindingAWSSigV4   BindingKind = "aws_sigv4"
	BindingOAuthToken BindingKind = "oauth_token"
)

type Tool struct {
	Name        string
	Route       Route
	Placeholder Placeholder
	Bindings    []Binding
	Exec        *Exec
}

type Placeholder struct {
	Env map[string]string
}

type Binding struct {
	Host       string
	Kind       BindingKind
	Credential string

	HeaderName string
	Template   string

	BasicUsername string
	BasicPassword string

	AWSService string
	AWSRegion  string

	TokenPath        string
	AccessToken      string
	PlaceholderToken string
}

type Exec struct {
	AllowedCommands []string
}
