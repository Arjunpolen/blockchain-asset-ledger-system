FROM hyperledger/fabric-ccenv:2.5 AS builder

WORKDIR /app

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -o asset-api .

FROM hyperledger/fabric-baseos:2.5

WORKDIR /app

COPY --from=builder /app/asset-api /app/asset-api

EXPOSE 8080

ENTRYPOINT ["/app/asset-api"]
