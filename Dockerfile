FROM golang:1.26.9 AS build
WORKDIR /src
 
COPY go.mod go.sum* ./
RUN go mod download
 
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/bot ./cmd/bot
 
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/bot /bot
COPY --from=build /src/data/index.json /data/index.json

USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/bot"]
 