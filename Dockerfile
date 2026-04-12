# ── Stage 1: build frontend ───────────────────────────────────────────────────
FROM node:22-alpine AS frontend-build

WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# ── Stage 2: build Go server ──────────────────────────────────────────────────
FROM ghcr.io/hybridgroup/opencv:4.10.0 AS go-build

WORKDIR /src
COPY server/go.mod server/go.sum ./
RUN go mod download

COPY server/ ./
RUN go build -o /server .
RUN go build -o /mock_robot ./cmd/mock_robot

# ── Stage 3: minimal runtime (same base as build to share libc/glibc ABI) ────
FROM debian:bullseye-slim AS runtime

# System libs: OpenCV runtime deps (no apt opencv/tbb packages — we copy from build)
RUN apt-get update && apt-get install -y --no-install-recommends \
        zlib1g \
        libjpeg62-turbo \
        libpng16-16 \
        libtiff5 \
        libgomp1 \
        ca-certificates \
        curl \
    && rm -rf /var/lib/apt/lists/*

# Copy OpenCV .so.410 and oneTBB (built with OpenCV) from build stage
COPY --from=go-build /usr/local/lib/libopencv_*.so.410 /usr/local/lib/
COPY --from=go-build /usr/local/lib/libtbb.so          /usr/local/lib/libtbb.so.12
RUN ln -s libtbb.so.12 /usr/local/lib/libtbb.so && ldconfig

WORKDIR /app

COPY --from=go-build /server     ./server
COPY --from=go-build /mock_robot ./mock_robot
COPY --from=frontend-build /app/frontend/dist ./frontend/dist
COPY server/calibration/calib.npz ./calibration/calib.npz

ENV FRONTEND_DIR=/app/frontend
ENV CALIB_DIR=/app/calibration

EXPOSE 8000

CMD ["/app/server", "-addr", ":8000"]
