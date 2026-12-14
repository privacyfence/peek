FROM golang:1.26.12@sha256:5f240956f965ebed294243ca174e775f8357e25d3a7bce8923d69c0909b08f7f AS build
WORKDIR /src
COPY go.mod ./
COPY main.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /contact-form . \
 && mkdir /data-empty

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /contact-form /contact-form
# Peek mounts a named volume at /data; an owned, empty directory in the image
# makes the volume writable by the non-root user (uid 65532).
COPY --from=build --chown=65532:65532 /data-empty /data
USER 65532:65532
ENTRYPOINT ["/contact-form"]
