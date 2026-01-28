VERSION := 0.0.1
FNAME := uv4_portal
KO_DOCKER_REPO := strunck

templ:
	templ generate

run:
	go run -ldflags="-X 'main.Version=${VERSION}'" \
	cmd/main.go

vet:
	go vet ./...

all: templ vet run
