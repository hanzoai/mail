# syntax=docker/dockerfile:1

ARG GO_VERSION=1.27
FROM golang:${GO_VERSION}-alpine AS build
WORKDIR /src

COPY . .
RUN GOPROXY=off CGO_ENABLED=0 go build \
    -mod=vendor \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/mail .

FROM alpine:3.21

ARG EXTRA_PACKAGES=""
RUN apk add --no-cache ca-certificates tzdata ${EXTRA_PACKAGES} \
    && addgroup -g 1000 -S mail \
    && adduser -u 1000 -S -G mail -h /mox mail \
    && mkdir -p /mox/config /mox/data /mox/web /mox/secrets \
    && chown -R 1000:1000 /mox

COPY --from=build /out/mail /bin/mail
RUN ln -s /bin/mail /bin/mox

WORKDIR /mox
ENV MOXCONF=/mox/config/mox.conf

# SMTP (incoming delivery)
EXPOSE 25/tcp
# SMTPS (submission with implicit TLS)
EXPOSE 465/tcp
# SMTP Submission (STARTTLS)
EXPOSE 587/tcp
# IMAP (STARTTLS)
EXPOSE 143/tcp
# IMAPS (implicit TLS)
EXPOSE 993/tcp
# HTTP (ACME HTTP-01, redirect, internal web/admin)
EXPOSE 80/tcp
# HTTPS (Webmail, WebAPI, MTA-STS, Autoconfig)
EXPOSE 443/tcp
# Internal HTTP / WebAPI / Admin (non-privileged listener)
EXPOSE 8080/tcp
# Prometheus metrics
EXPOSE 8010/tcp

USER 1000:1000

HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
    CMD wget -q --spider http://127.0.0.1:8010/metrics || nc -z 127.0.0.1 25 || exit 1

CMD ["/bin/mail", "serve"]
