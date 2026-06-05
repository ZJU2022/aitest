# UDB AI 拨测助手 — 团队内网 Web 服务
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd/ cmd/
COPY internal/ internal/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /dbassist ./cmd/dbassist

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 1000 app
WORKDIR /app
ENV DBASSIST_ROOT=/app
ENV TZ=Asia/Shanghai

COPY --from=build /dbassist /usr/local/bin/dbassist
COPY data/ data/
COPY skills/ skills/
COPY prompts/ prompts/
COPY config/nuwa-mysql-variable-groups.json config/nuwa-mysql-preflight-steps.json config/
COPY 1.md ./

RUN mkdir -p requirements output \
    && chown -R app:app /app
USER app
EXPOSE 8787
CMD ["dbassist", "serve", "0.0.0.0:8787"]
