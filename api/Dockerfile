# tenantkit: generated, do not edit
# Build from the repository root: docker build -f api/Dockerfile .
FROM golang:1.27.5-trixie@sha256:9e90ede802d84ae4c908cea5ebd9751386bd5c925d94e51c45b38844341e4e50 AS build
ENV GOTOOLCHAIN=local CGO_ENABLED=0
WORKDIR /src
COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /out/commsgun-api ./api/cmd/commsgun-api \
 && mkdir /out/data

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
LABEL org.opencontainers.image.source="https://github.com/davcs86/commsgun"
COPY --from=build /out/commsgun-api /commsgun-api
COPY --from=build --chown=10001:10001 /out/data /data
USER 10001:10001
ENV DATA_DIR=/data
VOLUME /data
EXPOSE 9201 9200 9203
ENTRYPOINT ["/commsgun-api"]
CMD ["serve"]
