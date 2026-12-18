FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/kk-sandbox-app .

FROM alpine:3.20
RUN adduser -D -H appuser
USER appuser
COPY --from=builder /out/kk-sandbox-app /usr/local/bin/kk-sandbox-app
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/kk-sandbox-app"]
