# Source:
# https://dev.to/sadeedpv/creating-a-dockerfile-for-your-go-backend-20n5 

# ==================
# Main image builder
# ==================
FROM golang:1.25.5-alpine3.23 AS builder

RUN apk add curl make git vim openssh

# Set destination for COPY
WORKDIR /app

# ======
#  CLI
# ======
FROM builder AS cli

# Go debugger
RUN CGO_ENABLED=0 go install -ldflags "-s -w -extldflags '-static'" github.com/go-delve/delve/cmd/dlv@latest