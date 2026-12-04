# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM golang:1.27.4 AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG TARGETOS
ARG TARGETARCH
ARG BUILD_VERSION=dev

RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build \
    -ldflags "-s -w -X github.com/brotherlogic/adventofcode-agentic/internal/version.BuildVersion=${BUILD_VERSION}" \
    -o /out/solver ./solver

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /out/solver /solver

EXPOSE 50052

ENTRYPOINT ["/solver"]
