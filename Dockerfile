# syntax=docker/dockerfile:1

# The dashboard is built first: the Go server embeds dashboard/dist.
FROM node:24-alpine AS dashboard
WORKDIR /src/dashboard
COPY dashboard/package.json dashboard/package-lock.json ./
RUN npm ci
COPY dashboard/ ./
RUN npm run build

FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=dashboard /src/dashboard/dist ./dashboard/dist
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/agentgrid-server ./cmd/agentgrid-server \
 && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/agentgrid ./cmd/agentgrid \
 && mkdir -p /out/data

# The client image is alpine-based so that command runtimes can run scripts.
FROM alpine:3.22 AS client
RUN adduser -D -u 10001 agent && mkdir -p /config && chown agent:agent /config
COPY --from=build /out/agentgrid /usr/local/bin/agentgrid
USER agent
ENV AGENTGRID_CONFIG_DIR=/config
VOLUME /config
ENTRYPOINT ["/usr/local/bin/agentgrid"]
CMD ["run"]

FROM gcr.io/distroless/static-debian12:nonroot AS server
COPY --from=build /out/agentgrid-server /usr/local/bin/agentgrid-server
# A named volume starts with the ownership of this directory, so the
# nonroot user can write the database.
COPY --from=build --chown=65532:65532 /out/data /data
ENV AGENTGRID_LISTEN_ADDR=:8080 \
    AGENTGRID_DB_PATH=/data/agentgrid.db
EXPOSE 8080
VOLUME /data
USER 65532:65532
HEALTHCHECK --interval=30s --timeout=5s CMD ["/usr/local/bin/agentgrid-server", "healthcheck"]
ENTRYPOINT ["/usr/local/bin/agentgrid-server"]
CMD ["serve"]
