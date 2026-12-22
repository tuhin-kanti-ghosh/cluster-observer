FROM golang:1.27.1-bookworm AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOOS=linux
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /out/observer ./cmd/observer

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/observer /observer
EXPOSE 8080
USER nonroot
VOLUME /data
ENTRYPOINT ["/observer"]
