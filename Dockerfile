# --- Build stage ---
FROM golang:1.22 AS build
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN --mount=type=cache,target=/root/.cache/go-build \
--mount=type=cache,target=/go/pkg/mod \
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /go-service ./cmd/server


# --- Runtime stage ---
FROM gcr.io/distroless/base-debian12:nonroot
ENV PORT=8088
WORKDIR /
COPY --from=build /go-service /go-service
USER nonroot:nonroot
EXPOSE 8088
ENTRYPOINT ["/go-service"]