# Headless server image (cmd/server): static Go binary + embedded UI on distroless.
#   docker build --build-arg VERSION=$(awk ... ) -t go-boilerplate-server .
#   docker run -p 127.0.0.1:8088:8088 -v app-data:/data go-boilerplate-server
# Token: `docker exec <id> cat /data/server.token`, or pass -e APP_TOKEN=... (≥ 32 chars).

FROM node:22.22-alpine AS ui
WORKDIR /src/frontend
RUN corepack enable
COPY frontend/package.json frontend/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY frontend/ ./
COPY internal/features/features.json /src/internal/features/features.json
RUN pnpm build

FROM golang:1.27-alpine AS server
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=ui /src/frontend/dist/client ./frontend/dist/client
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w -X main.version=${VERSION}" -o /out/server ./cmd/server \
 && mkdir -p /out/data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=server /out/server /server
COPY --from=server --chown=nonroot:nonroot /out/data /data
# Inside a container the server must listen on all interfaces; publish the
# port on 127.0.0.1 and put a TLS reverse proxy in front.
ENV APP_ADDR=0.0.0.0:8088 APP_ALLOW_REMOTE=1 APP_DATA_DIR=/data
VOLUME /data
EXPOSE 8088
USER nonroot
ENTRYPOINT ["/server"]
