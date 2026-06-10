FROM golang:1.25-alpine AS build
WORKDIR /src
COPY . .
WORKDIR /src/services/audit-service
RUN go build -o /out/service ./cmd

FROM alpine:3.20
COPY --from=build /out/service /service
EXPOSE 8090
ENTRYPOINT ["/service"]
