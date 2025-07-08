FROM golang:1.24 AS builder
LABEL authors="zyc"

WORKDIR /app
RUN go env -w  GOPROXY=https://goproxy.cn,direct
COPY . .
RUN go build -o /app/flare-admin .

FROM ubuntu:22.04
LABEL authors="zyc"
WORKDIR /app
COPY --from=builder /app/flare-admin /app/flare-admin
COPY application.yaml /app/application.yaml

EXPOSE 8800
CMD ["/app/flare-admin"]

