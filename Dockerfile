# Build both services
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/ ./cmd/... && mkdir /data

# Small final image with one service (SERVICE is auth or todo)
FROM gcr.io/distroless/static-debian12:nonroot
ARG SERVICE
COPY --from=build /out/${SERVICE} /app
COPY --from=build --chown=65532:65532 /data /data
ENTRYPOINT ["/app"]
