module feishu-nextjs-blog

go 1.27.5

require (
	github.com/golang-jwt/jwt/v5 v5.4.0
	github.com/microcosm-cc/bluemonday v1.0.27
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3
	github.com/tmaxmax/go-sse v0.12.0
	github.com/vercel/vercel-go/blob v0.0.0-20261214231948-6f5026bdc69c
	github.com/yuin/goldmark v1.8.8
	go.yaml.in/yaml/v3 v3.0.6
	golang.org/x/oauth2 v0.38.0
	golang.org/x/sync v0.25.0
	golang.org/x/text v0.45.0
)

require (
	github.com/aymerick/douceur v0.2.0 // indirect
	github.com/gorilla/css v1.0.1 // indirect
	golang.org/x/net v0.65.0 // indirect
)

ignore (
	"./src/app/api/[service]"
	"./src/app/api/guestbook/messages/[id]"
	./output
)
