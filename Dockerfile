FROM registry.access.redhat.com/ubi9/ubi-minimal:9.7
WORKDIR /app
COPY build/app /app/server
EXPOSE 3033
CMD ["/app/server"]
