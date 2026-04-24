FROM alpine:latest
RUN apk add --no-cache ca-certificates libc6-compat
WORKDIR /root/
COPY main .
COPY config.yaml .
COPY .env .
COPY migrations ./migrations
RUN chmod +x main
CMD ["./main"]
