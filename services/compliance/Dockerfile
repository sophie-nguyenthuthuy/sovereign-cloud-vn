# syntax=docker/dockerfile:1.7
FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY go.work go.work.sum* ./
COPY apps/api ./apps/api
COPY services ./services
COPY packages/sdk-go ./packages/sdk-go
WORKDIR /src/services/compliance
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags='-s -w' -o /out/compliance ./cmd

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/compliance /compliance
USER 65532:65532
EXPOSE 8082
ENTRYPOINT ["/compliance"]
