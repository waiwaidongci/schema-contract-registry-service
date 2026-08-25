FROM golang:1.22 AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /schema-registry ./cmd/schema-registry
FROM gcr.io/distroless/static-debian12
COPY --from=build /schema-registry /schema-registry
COPY --from=build /src/configs /configs
EXPOSE 8099
ENTRYPOINT ["/schema-registry"]
