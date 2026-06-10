FROM golang:1.25-alpine AS build
WORKDIR /src
COPY . .
WORKDIR /src/services/workout-tracking-service
RUN go build -o /out/service ./cmd

FROM alpine:3.20
COPY --from=build /out/service /service
EXPOSE 8085
ENTRYPOINT ["/service"]
