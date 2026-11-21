# ==============================================================================
# LAZARUS BLOCKCHAIN ENGINE - MULTI-STAGE OPTIMIZED PRODUCTION DOCKERFILE
# ==============================================================================

# STAGE 1: Compilación de lazarus-math-core (Rust)
FROM rust:1.82-bookworm AS rust-builder
WORKDIR /usr/src/lazarus-math-core
COPY lazarus-math-core/ .
RUN RUSTFLAGS="-C target-cpu=generic" cargo build --release

# STAGE 2: Compilación del binario lazarusd (Go)
FROM golang:1.23-bookworm AS go-builder
WORKDIR /go/src/lazarus
RUN apt-get update && apt-get install -y --no-install-recommends build-essential ca-certificates && rm -rf /var/lib/apt/lists/*
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Copiar artefactos de Rust para enlace FFI
COPY --from=rust-builder /usr/src/lazarus-math-core/target/release/liblazarus_math_core.a ./lazarus-math-core/target/release/
COPY --from=rust-builder /usr/src/lazarus-math-core/target/release/liblazarus_math_core.so ./lazarus-math-core/target/release/
ENV CGO_ENABLED=1
RUN go build -ldflags="-s -w" -o /go/bin/lazarusd ./cmd/lazarusd

# STAGE 3: Producción (Imagen ligera)
FROM debian:bookworm-slim AS runner
WORKDIR /root
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl jq python3 && rm -rf /var/lib/apt/lists/*
COPY --from=go-builder /go/bin/lazarusd /usr/local/bin/lazarusd
COPY dashboard /root/dashboard
COPY scripts /root/scripts
EXPOSE 26656 26657 8080 8081 8082 8083
ENTRYPOINT ["lazarusd"]
CMD ["start"]