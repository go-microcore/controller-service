FROM gcr.io/distroless/static:nonroot
ARG TARGETARCH
WORKDIR /
COPY --chmod=755 bin/controller-service_linux_${TARGETARCH} /controller-service
ENTRYPOINT ["/controller-service"]
CMD ["help"]
