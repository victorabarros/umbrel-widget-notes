# syntax=docker/dockerfile:1

FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY src ./src
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/widget-notes ./src

FROM scratch
COPY --from=build /out/widget-notes /widget-notes
USER 1000:1000
ENV DATA_DIR=/data PORT=8080
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 CMD ["/widget-notes", "-health"]
ENTRYPOINT ["/widget-notes"]
