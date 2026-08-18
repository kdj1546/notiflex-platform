FROM golang:1.24.6-alpine3.22 AS build

ARG VERSION=v0.1.0
ARG COMMIT=unknown

WORKDIR /src
COPY go.mod main.go main_test.go ./
RUN test -z "$(gofmt -l .)" && \
    CGO_ENABLED=0 GOOS=linux go test ./... && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath \
      -ldflags="-s -w -X main.version=${VERSION} -X main.commit=${COMMIT}" \
      -o /out/notiflex-api .

FROM scratch
COPY --from=build /out/notiflex-api /notiflex-api
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/notiflex-api"]
