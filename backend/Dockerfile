FROM golang:1.27 AS source
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .

FROM source AS test
CMD ["sh", "-c", "test -z \"$(gofmt -l . | tee /dev/stderr)\" && go vet ./... && go test -race ./..."]

FROM source AS build
RUN CGO_ENABLED=0 go build -o /bin/ ./cmd/...

FROM alpine:3 AS api
COPY --from=build /bin/api /bin/api
USER nobody
ENTRYPOINT ["/bin/api"]

FROM alpine:3 AS setup
COPY --from=build /bin/setup /bin/setup
USER nobody
ENTRYPOINT ["/bin/setup"]

FROM alpine:3 AS mockprovider
COPY --from=build /bin/mockprovider /bin/mockprovider
USER nobody
ENTRYPOINT ["/bin/mockprovider"]

FROM alpine:3 AS worker
COPY --from=build /bin/worker /bin/worker
USER nobody
ENTRYPOINT ["/bin/worker"]

FROM alpine:3 AS eval
COPY --from=build /bin/eval /bin/eval
# Root, because the report goes into a folder of the host.
ENTRYPOINT ["/bin/eval"]
