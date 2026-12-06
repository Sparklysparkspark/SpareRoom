# 1. Build the UI into static files
FROM node:22-alpine AS ui
WORKDIR /src/ui
COPY ui/package.json ui/package-lock.json ./
RUN npm ci
COPY ui/ ./
RUN npm run build

# 2. Build the Go server with the UI embedded
FROM golang:1.25-alpine AS server
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
COPY internal ./internal
COPY --from=ui /src/ui/build ./ui/build
RUN go test ./internal/... && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/spareroom .

# 3. Tiny runtime image: no shell. Runs as a non-root user by default; the
#    TrueNAS install file runs it as root with every capability dropped so it
#    can write rest-server's login file (see deploy/truenas/spareroom.yaml).
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=server /out/spareroom /spareroom
EXPOSE 8080
ENTRYPOINT ["/spareroom"]
