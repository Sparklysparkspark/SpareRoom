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
COPY go.mod ./
COPY main.go ./
COPY internal ./internal
COPY --from=ui /src/ui/build ./ui/build
RUN go test ./internal/... && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/spareroom .

# 3. Tiny runtime image: no shell, runs as a non-root user
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=server /out/spareroom /spareroom
EXPOSE 8080
ENTRYPOINT ["/spareroom"]
