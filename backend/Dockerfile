FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .

FROM builder AS build-api
RUN go build -o /bin/api ./cmd/api

FROM builder AS build-messaging
RUN go build -o /bin/messaging ./cmd/messaging

FROM builder AS build-push
RUN go build -o /bin/push ./cmd/push

FROM alpine:3.19 AS api
COPY --from=build-api /bin/api /bin/api
ENTRYPOINT ["/bin/api"]

FROM alpine:3.19 AS messaging
COPY --from=build-messaging /bin/messaging /bin/messaging
ENTRYPOINT ["/bin/messaging"]

FROM alpine:3.19 AS push
COPY --from=build-push /bin/push /bin/push
ENTRYPOINT ["/bin/push"]
