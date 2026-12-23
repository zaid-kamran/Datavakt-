FROM golang:1.27.5 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 go build -o /app .

FROM gcr.io/distroless/static-debian12
COPY --from=build /app /app
COPY ai-engine/eval_report.json /ai-engine/eval_report.json
EXPOSE 8080
CMD ["/app"]