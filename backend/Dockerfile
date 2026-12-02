# Backend de Cuadre: binario estático en una imagen mínima, sin shell y sin root.
FROM golang:1.26.11-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app/api ./cmd/api \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app/seed ./cmd/seed \
 && mkdir -p /out/data/cargas

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/app /app
# La carpeta de originales ya pertenece al usuario sin privilegios (65532): un volumen nuevo hereda ese dueño.
COPY --from=build --chown=65532:65532 /out/data /data
ENV LISTEN_HOST=0.0.0.0 \
    PORT=8090 \
    GIN_MODE=release \
    CARGAS_DIR=/data/cargas
USER nonroot:nonroot
EXPOSE 8090
ENTRYPOINT ["/app/api"]
