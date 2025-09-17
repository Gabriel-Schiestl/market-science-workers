FROM golang:1.24-alpine AS build-stage

WORKDIR /app

COPY . /app

RUN go mod download

RUN go build -o main ./cmd

FROM debian:bullseye-slim AS production-stage

WORKDIR /usr/local/bin

COPY --from=build-stage /app/main .

CMD [ "./main" ]
