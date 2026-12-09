FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod tidy && go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /vps-tracker .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
ENV TZ=Europe/Moscow
COPY --from=builder /vps-tracker /vps-tracker
EXPOSE 8080
ENTRYPOINT ["/vps-tracker"]
