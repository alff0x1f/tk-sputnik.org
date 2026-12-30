FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETOS TARGETARCH
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w -X main.version=$VERSION" -o /out/ ./cmd/sputnik ./cmd/phpbb-import ./cmd/wordpress-import
RUN mkdir /media-dir

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/ /
# A new volume gets the owner of this directory. The user of the image must be able to write there.
COPY --from=build --chown=nonroot:nonroot /media-dir /data/media
ENV MEDIA_DIR=/data/media
VOLUME /data/media
EXPOSE 8000
ENTRYPOINT ["/sputnik"]
