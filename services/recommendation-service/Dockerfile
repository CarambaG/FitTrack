FROM golang:1.25-alpine AS build
WORKDIR /src
COPY . .
WORKDIR /src/services/recommendation-service
RUN go build -o /out/service ./cmd

FROM alpine:3.20
COPY --from=build /out/service /service
EXPOSE 8087
ENTRYPOINT ["/service"]
