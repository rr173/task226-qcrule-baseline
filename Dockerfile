FROM docker.m.daocloud.io/library/golang:1.26.3-bookworm

ENV CGO_ENABLED=0 \
    GOPROXY=https://goproxy.cn,direct \
    GOSUMDB=sum.golang.google.cn \
    GOTOOLCHAIN=local

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /out/qcrule ./cmd/qcrule

FROM docker.m.daocloud.io/library/alpine:3.20
RUN adduser -D -u 10001 qcrule
WORKDIR /app
COPY --from=0 /out/qcrule /app/qcrule
RUN chown -R qcrule:qcrule /app
USER qcrule
ENTRYPOINT ["/app/qcrule"]
CMD ["--smoke-test"]
