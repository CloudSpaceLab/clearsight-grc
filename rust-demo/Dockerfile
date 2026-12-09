FROM rust:1.100.1-bookworm AS build
WORKDIR /workspace
COPY backend ./backend
COPY frontend ./frontend
WORKDIR /workspace/backend
RUN cargo build --locked --release --jobs 2 --bin clearsight-backend

FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl \
    && rm -rf /var/lib/apt/lists/*
COPY --from=build /workspace/backend/target/release/clearsight-backend /usr/local/bin/clearsight-backend
USER 10001:10001
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/clearsight-backend"]
