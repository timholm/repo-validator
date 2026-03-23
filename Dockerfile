FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git make

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN make build

FROM alpine:3.20

RUN apk add --no-cache git ca-certificates

COPY --from=builder /src/bin/repo-validator /usr/local/bin/repo-validator

# Install Go in runtime image -- the validator needs to `go build` cloned repos
COPY --from=builder /usr/local/go /usr/local/go
ENV PATH="/usr/local/go/bin:${PATH}"

ENTRYPOINT ["repo-validator"]
