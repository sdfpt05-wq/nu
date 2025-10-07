FROM golang:1.18-alpine AS development

ARG GIT_TOKEN
ARG USERNAME
# Set necessary environmet variables needed for our image
ENV GO111MODULE=on \
	CGO_ENABLED=1 \
	GOOS=linux \
	GOARCH=amd64

RUN apk add build-base

RUN apk --no-cache add make git gcc libtool musl-dev ca-certificates dumb-init

RUN apk update && apk add git

RUN apk update && apk add openssl

# Move to working directory /build
WORKDIR /build

# Set GOPRIVATE to environment
RUN go env -w GOPRIVATE=dev.azure.com/*

# Add authentication entry to .gitconfig file
RUN git config --global url."https://pat:$GIT_TOKEN@dev.azure.com/novekio/novek-cloud".insteadOf "https://dev.azure.com/novekio/novek-cloud"

# Copy and download dependency using go mod
COPY go.mod .
COPY go.sum .
RUN go mod download

# Copy the code into the container
COPY . .

# Command to run in development
ENTRYPOINT ["go", "run", "main.go", "serve"]

FROM development AS builder

# Build the application
RUN go build -o main .

# Move to /dist directory as the place for resulting binary folder
WORKDIR /dist
# Copy binary from build to main folder
RUN cp /build/main .

# Build a small image
FROM golang:alpine AS production
COPY --from=builder /dist/main /

RUN mkdir -p ./certs/
RUN mkdir -p /root/scripts
COPY /.docker/golang/proxy-server.sh /root/scripts/proxy-server.sh
COPY /.docker/golang/entry-server.sh /root/scripts/entry-server.sh

RUN chmod u+x /root/scripts/entry-server.sh
RUN chmod u+x /root/scripts/proxy-server.sh


# Command to run
CMD ["/root/scripts/entry-server.sh"]