FROM golang:1.27-trixie AS builder

WORKDIR /src/app
# Adding go.mod and go.sum and downloading dependencies first
# This is done to leverage Docker layer caching
COPY go.mod go.sum ./
RUN go mod download

# Downloading the tailwind binary
# This is done first to leverage Docker layer caching
RUN go tool tailo download -v v4.0.6

COPY . .

# Generating the Tailwind CSS styles with the tailwind binary previously downloaded.
RUN go tool tailo --i internal/system/assets/tailwind.css -o internal/system/assets/application.css

# Building the migrate command with necessary tags
RUN CGO_ENABLED=1 go build -tags osusergo,netgo -buildvcs=false -o bin/migrate ./cmd/migrate

# Building the app with necessary tags
RUN CGO_ENABLED=1 go build -tags osusergo,netgo -buildvcs=false -o bin/app ./cmd/app

FROM debian:trixie-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends tzdata ca-certificates \
    && rm -rf /var/lib/apt/lists/*

# Copying binaries from the builder stage
COPY --from=builder /src/app/bin/app /usr/local/bin/app
COPY --from=builder /src/app/bin/migrate /usr/local/bin/migrate

CMD ["/bin/sh", "-c", "migrate && exec app"]
