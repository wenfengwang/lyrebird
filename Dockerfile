FROM golang:1.26-bookworm AS build

WORKDIR /src
COPY go.mod go.sum ./
COPY cmd ./cmd
COPY internal ./internal
RUN go build -trimpath -o /out/lyre ./cmd/lyre

FROM debian:bookworm-slim

RUN useradd --create-home --home-dir /var/lib/lyrebird --shell /usr/sbin/nologin lyrebird
COPY --from=build /out/lyre /usr/local/bin/lyre

ENV LYREBIRD_HOME=/var/lib/lyrebird
VOLUME ["/var/lib/lyrebird"]
EXPOSE 8181

USER lyrebird
ENTRYPOINT ["lyre"]
CMD ["serve", "-listen", "0.0.0.0:8181"]
