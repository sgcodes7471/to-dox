FROM golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN go vet ./... && go test -race ./...
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /to-dox ./cmd/to-dox

FROM scratch
LABEL app.to-dox.persistence="1"
COPY --from=build /to-dox /to-dox
USER 65532:65532
ENTRYPOINT ["/to-dox"]
CMD ["serve"]
