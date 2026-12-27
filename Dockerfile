FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETOS TARGETARCH
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w -X main.version=$VERSION" -o /sputnik ./cmd/sputnik

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /sputnik /sputnik
EXPOSE 8000
ENTRYPOINT ["/sputnik"]
