FROM golang:1.27-alpine AS build

WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /out/golauth .

FROM alpine:3.22

COPY --from=build /out/golauth /usr/local/bin/golauth
USER 65532:65532
ENTRYPOINT ["golauth"]
