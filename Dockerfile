FROM gcr.io/distroless/base
ARG TARGETPLATFORM
COPY $TARGETPLATFORM/latest /
ENTRYPOINT ["/latest"]
