FROM golang:1.24 AS builder
LABEL authors="zyc"

WORKDIR /app
RUN go env -w  GOPROXY=https://goproxy.cn,direct
COPY . .
RUN go build -o /app/flare-admin .

FROM alpine:3.18
LABEL authors="zyc"
WORKDIR /app
COPY --from=builder /app/flare-admin /app/flare-admin

EXPOSE 8800
CMD ["/app/flare-admin"]

