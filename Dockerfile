FROM golang:1.24-bookworm AS go-build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/studio ./cmd/server
FROM node:22-bookworm-slim AS web-build
WORKDIR /web
COPY web/package*.json ./
RUN npm ci
COPY web .
RUN npm run build
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=go-build /out/studio /studio
COPY --from=web-build /web/dist /web/dist
ENTRYPOINT ["/studio"]
