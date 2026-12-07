# syntax=docker/dockerfile:1
FROM gcr.io/distroless/static-debian13:nonroot

ARG TARGETOS
ARG TARGETARCH

COPY dist/2captcha_exporter_${TARGETOS}_${TARGETARCH}_*/2captcha_exporter /2captcha_exporter

ENTRYPOINT ["/2captcha_exporter"]
