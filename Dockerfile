FROM golang:1.27-alpine AS build
WORKDIR /src
COPY backend/ ./
ENV CGO_ENABLED=0
RUN go build -trimpath -ldflags "-s -w" -o /out/library ./cmd/server

FROM gcr.io/distroless/static:nonroot
COPY --from=build /out/library /library
EXPOSE 8080
ENV DB_PATH=/data/library.db NO_BROWSER=1
VOLUME ["/data"]
USER nonroot:nonroot
ENTRYPOINT ["/library"]
