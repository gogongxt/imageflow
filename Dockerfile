# Run make release first; the container and the downloadable CLI share the same binary.
FROM scratch
ARG TARGETARCH
ARG VERSION=dev
ARG REVISION
LABEL org.opencontainers.image.source="https://github.com/gogongxt/imageflow" \
      org.opencontainers.image.licenses="AGPL-3.0-or-later" \
      org.opencontainers.image.version=$VERSION \
      org.opencontainers.image.revision=$REVISION
COPY LICENSE dist/NOTICE /licenses/
COPY dist/${TARGETARCH}/imageflow /imageflow
ENV IMAGEFLOW_DATA_DIR=/data IMAGEFLOW_BIND=0.0.0.0 GOMEMLIMIT=480MiB
USER 10001:10001
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s CMD ["/imageflow", "healthcheck"]
ENTRYPOINT ["/imageflow"]
CMD ["serve"]
