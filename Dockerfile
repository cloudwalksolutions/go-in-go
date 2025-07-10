FROM golang:1.23.4 AS builder

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . ./

ARG CGO_ENABLED=0

RUN CGO_ENABLED=${CGO_ENABLED} go build -ldflags="-s -w" -o server cmd/server/main.go


FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /build/server /usr/bin/server

EXPOSE 8000

ENTRYPOINT ["/usr/bin/server"]

