FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod ./
COPY *.go ./
COPY web ./web
RUN go test ./... && go build -o flowboard-api .

FROM alpine:3.20
RUN adduser -D -u 10001 appuser
USER appuser
COPY --from=build /app/flowboard-api /flowboard-api
EXPOSE 8080
ENTRYPOINT ["/flowboard-api"]
